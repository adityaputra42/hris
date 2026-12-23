package shiftassignments

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/master"
	"app/models"
	"app/support/rbac"
)

var resource = master.Resource{
	Title:      "Jadwal Shift",
	Singular:   "Jadwal Shift",
	Path:       "/shift-assignments",
	Permission: rbac.ScheduleManage,
}

type Filters struct {
	Page int `json:"page"`
}

type Assign struct {
	EmployeeID int64      `json:"employee_id"`
	ShiftID    int64      `json:"shift_id"`
	StartDate  date.Date  `json:"start_date"`
	EndDate    *date.Date `json:"end_date"`
	DaysOfWeek []int      `json:"days_of_week"`
	Notes      *string    `json:"notes"`
}

func (f *Assign) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmployeeID, rule.Required, model.Exists[models.Employee]()),
		rule.Field(&f.ShiftID, rule.Required, model.Exists[models.Shift]()),
		rule.Field(&f.StartDate, rule.Required),
		rule.Field(&f.EndDate, rule.AfterOrEqual(&f.StartDate)),
		rule.Field(&f.DaysOfWeek, rule.Required, rule.Each(rule.Between(1, 7))),
		rule.Field(&f.Notes, rule.Max(1000)),
	)
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	scope, err := access.Employees(r, models.CurrentUser(r).ID, rbac.ScheduleView)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.EmployeeShiftAssignment]().OrderByDesc("start_date")
	if !scope.Unrestricted() {
		query = query.WhereIn("employee_id", scope.IDs())
	}

	page, err := query.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	employees, err := model.Query[models.Employee]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	shifts, err := model.Query[models.Shift]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	people := make(map[int64]string, len(employees))
	for _, employee := range employees {
		people[employee.ID] = employee.FullName
	}

	names := make(map[int64]string, len(shifts))
	for _, shift := range shifts {
		names[shift.ID] = shift.Name
	}

	rows := page.Map(func(a models.EmployeeShiftAssignment) map[string]any {
		days := []int{}
		if a.DaysOfWeek != nil {
			days = a.DaysOfWeek.V
		}

		return map[string]any{
			"id":         a.ID,
			"employee":   people[a.EmployeeID],
			"shift":      names[a.ShiftID],
			"start_date": a.StartDate,
			"end_date":   a.EndDate,
			"days":       days,
		}
	})

	return inertia.Render("Schedules/Index", inertia.Props{"assignments": rows.WithQueryString()})
}

func Create(r *web.Request) *web.Response {
	fields, err := formFields(r)
	if err != nil {
		return web.Fail(err)
	}

	values := map[string]any{"days_of_week": []int{1, 2, 3, 4, 5}}

	return resource.Form("/shift-assignments", "post", fields, values, false)
}

func formFields(r *web.Request) ([]master.Field, error) {
	scope, err := access.Employees(r, models.CurrentUser(r).ID, rbac.ScheduleManage)
	if err != nil {
		return nil, err
	}

	query := scope.Filter(model.Query[models.Employee]().WhereEq("employment_status", "active").OrderBy("full_name"))

	employees, err := query.Get(r)
	if err != nil {
		return nil, err
	}

	shifts, err := model.Query[models.Shift]().WhereEq("is_active", true).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	people := make([]master.Option, len(employees))
	for i, employee := range employees {
		people[i] = master.Option{Value: employee.ID, Label: employee.FullName + " (" + employee.EmployeeNumber + ")"}
	}

	options := make([]master.Option, len(shifts))
	for i, shift := range shifts {
		options[i] = master.Option{Value: shift.ID, Label: shift.Name}
	}

	return []master.Field{
		{Name: "employee_id", Label: "Karyawan", Type: "select", Options: people},
		{Name: "shift_id", Label: "Shift", Type: "select", Options: options},
		{Name: "start_date", Label: "Mulai", Type: "date"},
		{Name: "end_date", Label: "Selesai", Type: "date", Hint: "Kosongkan bila berlaku seterusnya."},
		{Name: "days_of_week", Label: "Hari kerja", Type: "weekdays"},
		{Name: "notes", Label: "Catatan", Type: "textarea"},
	}, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Assign]()
	if err != nil {
		return web.Fail(err)
	}

	if err := access.AuthorizeEmployee(r, rbac.ScheduleManage, form.EmployeeID); err != nil {
		return web.Fail(err)
	}

	overlapping, err := model.Query[models.EmployeeShiftAssignment]().
		WhereEq("employee_id", form.EmployeeID).
		WhereGroup(func(q *model.Builder[models.EmployeeShiftAssignment]) *model.Builder[models.EmployeeShiftAssignment] {
			return q.WhereNull("end_date").OrWhereGe("end_date", form.StartDate)
		}).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	for _, existing := range overlapping {
		if form.EndDate == nil || !existing.StartDate.After(*form.EndDate) {
			return web.Invalid("start_date", "Periode ini bertabrakan dengan jadwal shift yang sudah ada.")
		}
	}

	days := db.NewJSON(form.DaysOfWeek)
	actor := models.CurrentUser(r)

	assignment := models.EmployeeShiftAssignment{
		EmployeeID:       form.EmployeeID,
		ShiftID:          form.ShiftID,
		StartDate:        form.StartDate,
		EndDate:          form.EndDate,
		DaysOfWeek:       &days,
		Source:           "manual",
		AssignedByUserID: &actor.ID,
		Notes:            form.Notes,
	}
	if err := model.Create(r, &assignment); err != nil {
		return web.Fail(err)
	}

	if err := audit.Created(r, "shift_assignment.created", "shift_assignment", assignment.ID, assignment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Jadwal shift ditambahkan.")

	return web.RedirectRoute("shift-assignments.index")
}

func Destroy(r *web.Request) *web.Response {
	assignment, err := model.FromRoute[models.EmployeeShiftAssignment](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := access.AuthorizeEmployee(r, rbac.ScheduleManage, assignment.EmployeeID); err != nil {
		return web.Fail(err)
	}

	today := date.Of(date.Now(r))

	err = db.Transaction(r, func(ctx context.Context) error {
		if !assignment.StartDate.Before(today) {
			return model.Delete(ctx, &assignment)
		}

		return model.Update(ctx, &assignment, db.Values{"end_date": today.AddDays(-1)})
	})
	if err != nil {
		return web.Fail(err)
	}

	err = audit.Event(r, "shift_assignment.ended", "shift_assignment", assignment.ID, nil)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Jadwal shift diakhiri.")

	return web.Back()
}
