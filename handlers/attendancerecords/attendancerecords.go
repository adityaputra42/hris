package attendancerecords

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/attendance"
	"app/models"
	"app/support/rbac"
)

type Filters struct {
	From string `json:"from"`
	To   string `json:"to"`
	Page int    `json:"page"`
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	today := date.Of(date.Now(r))

	from, err := date.Parse(filters.From)
	if err != nil {
		from = today.AddDays(-6)
	}

	to, err := date.Parse(filters.To)
	if err != nil {
		to = today
	}

	filters.From, filters.To = from.String(), to.String()

	scope, err := access.Employees(r, models.CurrentUser(r).ID, rbac.AttendanceView)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.AttendanceSession]().
		WhereBetween("work_date", from, to).
		OrderByDesc("work_date").
		OrderBy("employee_id")

	if !scope.Unrestricted() {
		query = query.WhereIn("employee_id", scope.IDs())
	}

	page, err := query.Paginate(r, r.Page(25))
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

	people := make(map[int64]models.Employee, len(employees))
	for _, employee := range employees {
		people[employee.ID] = employee
	}

	names := make(map[int64]string, len(shifts))
	for _, shift := range shifts {
		names[shift.ID] = shift.Name
	}

	rows := page.Map(func(s models.AttendanceSession) map[string]any {
		shift := ""
		if s.ShiftID != nil {
			shift = names[*s.ShiftID]
		}

		return map[string]any{
			"id":                  s.ID,
			"employee":            people[s.EmployeeID].FullName,
			"employee_number":     people[s.EmployeeID].EmployeeNumber,
			"work_date":           s.WorkDate,
			"shift":               shift,
			"clock_in_at":         s.ClockInAt,
			"clock_out_at":        s.ClockOutAt,
			"status":              s.Status,
			"worked_minutes":      s.WorkedMinutes,
			"late_minutes":        s.LateMinutes,
			"early_leave_minutes": s.EarlyLeaveMinutes,
		}
	})

	return inertia.Render("Attendance/Records", inertia.Props{
		"sessions": rows.WithQueryString(),
		"filters":  filters,
		"timezone": attendance.Location(r).String(),
	})
}
