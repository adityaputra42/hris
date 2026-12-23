package employees

import (
	"context"
	"fmt"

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
	"app/org"
	"app/support/rbac"
)

var resource = master.Resource{
	Title:      "Karyawan",
	Singular:   "Karyawan",
	Path:       "/employees",
	Permission: rbac.EmployeeCreate,
}

type Filters struct {
	Q          string `json:"q"`
	Status     string `json:"status"`
	Department int64  `json:"department"`
	Page       int    `json:"page"`
}

type StoreEmployee struct {
	EmployeeNumber   string     `json:"employee_number" transform:"uppercase"`
	FullName         string     `json:"full_name"`
	Email            *string    `json:"email"`
	Phone            *string    `json:"phone"`
	BirthPlace       *string    `json:"birth_place"`
	BirthDate        *date.Date `json:"birth_date"`
	Gender           *string    `json:"gender"`
	MaritalStatus    *string    `json:"marital_status"`
	Religion         *string    `json:"religion"`
	NationalID       *string    `json:"national_id"`
	TaxID            *string    `json:"tax_id"`
	BpjsEmploymentNo *string    `json:"bpjs_employment_no"`
	BpjsHealthNo     *string    `json:"bpjs_health_no"`
	JoinDate         date.Date  `json:"join_date"`
	ProbationEndDate *date.Date `json:"probation_end_date"`
	EmploymentStatus string     `json:"employment_status"`
	BranchID         *int64     `json:"branch_id"`
	DepartmentID     *int64     `json:"department_id"`
	PositionID       *int64     `json:"position_id"`
	EmploymentTypeID *int64     `json:"employment_type_id"`
	ManagerID        *int64     `json:"manager_id"`
	UserID           *int64     `json:"user_id"`
}

func (f *StoreEmployee) Rules(r *web.Request) (validation.Rules, error) {
	companyID, err := org.CompanyID(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.EmployeeNumber, rule.Required, rule.Max(50),
			model.Unique[models.Employee]("employee_number").Where("company_id", companyID)),
		rule.Field(&f.FullName, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.BirthPlace, rule.Max(255)),
		rule.Field(&f.Gender, rule.In(genders...)),
		rule.Field(&f.MaritalStatus, rule.In(maritalStatus...)),
		rule.Field(&f.Religion, rule.In(religions...)),
		rule.Field(&f.NationalID, rule.Max(50)),
		rule.Field(&f.TaxID, rule.Max(50)),
		rule.Field(&f.BpjsEmploymentNo, rule.Max(50)),
		rule.Field(&f.BpjsHealthNo, rule.Max(50)),
		rule.Field(&f.JoinDate, rule.Required),
		rule.Field(&f.EmploymentStatus, rule.Required, rule.In(startStatuses...)),
		rule.Field(&f.BranchID, model.Exists[models.Branch]()),
		rule.Field(&f.DepartmentID, model.Exists[models.Department]()),
		rule.Field(&f.PositionID, model.Exists[models.Position]()),
		rule.Field(&f.EmploymentTypeID, model.Exists[models.EmploymentType]()),
		rule.Field(&f.ManagerID, model.Exists[models.Employee]()),
		rule.Field(&f.UserID, model.Exists[models.User](), model.Unique[models.Employee]("user_id")),
	), nil
}

type UpdateEmployee struct {
	EmployeeNumber   string     `json:"employee_number" transform:"uppercase"`
	FullName         string     `json:"full_name"`
	Email            *string    `json:"email"`
	Phone            *string    `json:"phone"`
	BirthPlace       *string    `json:"birth_place"`
	BirthDate        *date.Date `json:"birth_date"`
	Gender           *string    `json:"gender"`
	MaritalStatus    *string    `json:"marital_status"`
	Religion         *string    `json:"religion"`
	NationalID       *string    `json:"national_id"`
	TaxID            *string    `json:"tax_id"`
	BpjsEmploymentNo *string    `json:"bpjs_employment_no"`
	BpjsHealthNo     *string    `json:"bpjs_health_no"`
	JoinDate         date.Date  `json:"join_date"`
	ProbationEndDate *date.Date `json:"probation_end_date"`
	UserID           *int64     `json:"user_id"`
}

func (f *UpdateEmployee) Rules(r *web.Request) (validation.Rules, error) {
	companyID, err := org.CompanyID(r)
	if err != nil {
		return validation.Rules{}, err
	}

	employee, err := model.FromRoute[models.Employee](r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.EmployeeNumber, rule.Required, rule.Max(50),
			model.Unique[models.Employee]("employee_number").Where("company_id", companyID).Ignore(employee)),
		rule.Field(&f.FullName, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.BirthPlace, rule.Max(255)),
		rule.Field(&f.Gender, rule.In(genders...)),
		rule.Field(&f.MaritalStatus, rule.In(maritalStatus...)),
		rule.Field(&f.Religion, rule.In(religions...)),
		rule.Field(&f.NationalID, rule.Max(50)),
		rule.Field(&f.TaxID, rule.Max(50)),
		rule.Field(&f.BpjsEmploymentNo, rule.Max(50)),
		rule.Field(&f.BpjsHealthNo, rule.Max(50)),
		rule.Field(&f.JoinDate, rule.Required),
		rule.Field(&f.UserID, model.Exists[models.User](), model.Unique[models.Employee]("user_id").Ignore(employee)),
	), nil
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	scope, err := access.Employees(r, models.CurrentUser(r).ID, rbac.EmployeeView)
	if err != nil {
		return web.Fail(err)
	}

	query := scope.Filter(model.Query[models.Employee]().OrderBy("full_name"))

	if filters.Q != "" {
		pattern := "%" + filters.Q + "%"

		query = query.WhereGroup(func(q *model.Builder[models.Employee]) *model.Builder[models.Employee] {
			return q.WhereLike("full_name", pattern, false).OrWhereLike("employee_number", pattern, false)
		})
	}

	if filters.Status != "" {
		query = query.WhereEq("employment_status", filters.Status)
	}

	if filters.Department != 0 {
		query = query.WhereEq("department_id", filters.Department)
	}

	page, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	lookups, err := LoadLookups(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := page.Map(func(e models.Employee) map[string]any {
		return map[string]any{
			"id":              e.ID,
			"employee_number": e.EmployeeNumber,
			"full_name":       e.FullName,
			"department":      Name(lookups.Departments, e.DepartmentID),
			"position":        Name(lookups.Positions, e.PositionID),
			"status":          e.EmploymentStatus,
			"join_date":       e.JoinDate,
		}
	})

	return inertia.Render("Employees/Index", inertia.Props{
		"employees":   rows.WithQueryString(),
		"filters":     filters,
		"departments": optionsOf(lookups.Departments),
		"statuses":    choices("active", "probation", "suspended", "resigned", "terminated"),
	})
}

func formFields(sensitive, assignment bool, lookups Lookups, linkable []master.Option) []master.Field {
	fields := []master.Field{
		{Type: "heading", Label: "Data pribadi"},
		{Name: "employee_number", Label: "Nomor karyawan", Type: "text"},
		{Name: "full_name", Label: "Nama lengkap", Type: "text"},
		{Name: "email", Label: "Email", Type: "text"},
		{Name: "phone", Label: "Telepon", Type: "text"},
		{Name: "birth_place", Label: "Tempat lahir", Type: "text"},
		{Name: "birth_date", Label: "Tanggal lahir", Type: "date"},
		{Name: "gender", Label: "Jenis kelamin", Type: "select", Options: choices(genders...)},
		{Name: "marital_status", Label: "Status pernikahan", Type: "select", Options: choices(maritalStatus...)},
		{Name: "religion", Label: "Agama", Type: "select", Options: choices(religions...)},
	}

	if sensitive {
		fields = append(fields,
			master.Field{Type: "heading", Label: "Identitas (sensitif)"},
			master.Field{Name: "national_id", Label: "NIK", Type: "text"},
			master.Field{Name: "tax_id", Label: "NPWP", Type: "text"},
			master.Field{Name: "bpjs_employment_no", Label: "BPJS Ketenagakerjaan", Type: "text"},
			master.Field{Name: "bpjs_health_no", Label: "BPJS Kesehatan", Type: "text"},
		)
	}

	fields = append(fields,
		master.Field{Type: "heading", Label: "Kepegawaian"},
		master.Field{Name: "join_date", Label: "Tanggal bergabung", Type: "date"},
		master.Field{Name: "probation_end_date", Label: "Akhir masa percobaan", Type: "date"},
	)

	if assignment {
		fields = append(fields,
			master.Field{Name: "employment_status", Label: "Status", Type: "select", Options: choices(startStatuses...)},
			master.Field{Name: "branch_id", Label: "Cabang", Type: "select", Options: optionsOf(lookups.Branches)},
			master.Field{Name: "department_id", Label: "Departemen", Type: "select", Options: optionsOf(lookups.Departments)},
			master.Field{Name: "position_id", Label: "Jabatan", Type: "select", Options: optionsOf(lookups.Positions)},
			master.Field{Name: "employment_type_id", Label: "Tipe kepegawaian", Type: "select", Options: optionsOf(lookups.Types)},
			master.Field{Name: "manager_id", Label: "Atasan langsung", Type: "select", Options: optionsOf(lookups.Employees)},
		)
	}

	return append(fields,
		master.Field{Type: "heading", Label: "Akun login"},
		master.Field{Name: "user_id", Label: "Akun pengguna", Type: "select", Options: linkable,
			Hint: "Hubungkan agar karyawan dapat masuk dan melihat datanya sendiri."},
	)
}

func linkableUsers(ctx context.Context, current *int64) ([]master.Option, error) {
	linked, err := model.Query[models.Employee]().WhereNotNull("user_id").Pluck[int64](ctx, "user_id")
	if err != nil {
		return nil, err
	}

	users, err := model.Query[models.User]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	taken := make(map[int64]bool, len(linked))
	for _, id := range linked {
		taken[id] = true
	}

	options := make([]master.Option, 0, len(users))

	for _, user := range users {
		if taken[user.ID] && (current == nil || *current != user.ID) {
			continue
		}

		options = append(options, master.Option{Value: user.ID, Label: user.Name + " (" + user.Email + ")"})
	}

	return options, nil
}

func canSensitive(r *web.Request, employeeID int64) (bool, error) {
	return access.CanForEmployee(r, rbac.EmployeeViewSensitive, employeeID)
}

func Create(r *web.Request) *web.Response {
	lookups, err := LoadLookups(r)
	if err != nil {
		return web.Fail(err)
	}

	linkable, err := linkableUsers(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	grants, err := access.Grants(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	count, err := model.Query[models.Employee]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	values := map[string]any{
		"employee_number":   fmt.Sprintf("EMP-%04d", count+1),
		"employment_status": "active",
	}

	fields := formFields(grants.Can(rbac.EmployeeViewSensitive), true, lookups, linkable)

	return resource.Form("/employees", "post", fields, values, false)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreEmployee]()
	if err != nil {
		return web.Fail(err)
	}

	companyID, err := org.CompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	grants, err := access.Grants(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	employee := models.Employee{
		CompanyID:        companyID,
		UserID:           form.UserID,
		EmployeeNumber:   form.EmployeeNumber,
		FullName:         form.FullName,
		Email:            form.Email,
		Phone:            form.Phone,
		BirthPlace:       form.BirthPlace,
		BirthDate:        form.BirthDate,
		Gender:           form.Gender,
		MaritalStatus:    form.MaritalStatus,
		Religion:         form.Religion,
		EmploymentStatus: form.EmploymentStatus,
		JoinDate:         form.JoinDate,
		ProbationEndDate: form.ProbationEndDate,
		BranchID:         form.BranchID,
		DepartmentID:     form.DepartmentID,
		PositionID:       form.PositionID,
		EmploymentTypeID: form.EmploymentTypeID,
		ManagerID:        form.ManagerID,
	}

	if grants.Can(rbac.EmployeeViewSensitive) {
		employee.NationalID = form.NationalID
		employee.TaxID = form.TaxID
		employee.BpjsEmploymentNo = form.BpjsEmploymentNo
		employee.BpjsHealthNo = form.BpjsHealthNo
	}

	actor := models.CurrentUser(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &employee); err != nil {
			return err
		}

		return model.Create(ctx, &models.EmployeeHistory{
			EmployeeID:       employee.ID,
			ChangeType:       "join",
			EffectiveDate:    employee.JoinDate,
			BranchID:         employee.BranchID,
			DepartmentID:     employee.DepartmentID,
			PositionID:       employee.PositionID,
			EmploymentTypeID: employee.EmploymentTypeID,
			ManagerID:        employee.ManagerID,
			EmploymentStatus: &employee.EmploymentStatus,
			ChangedByUserID:  &actor.ID,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Created(r, "employee.created", "employee", employee.ID, employee); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Karyawan berhasil ditambahkan.")

	return web.Redirect(fmt.Sprintf("/employees/%d", employee.ID))
}

func Edit(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := access.AuthorizeEmployee(r, rbac.EmployeeUpdate, employee.ID); err != nil {
		return web.Fail(err)
	}

	sensitive, err := canSensitive(r, employee.ID)
	if err != nil {
		return web.Fail(err)
	}

	linkable, err := linkableUsers(r, employee.UserID)
	if err != nil {
		return web.Fail(err)
	}

	fields := formFields(sensitive, false, Lookups{}, linkable)

	values := map[string]any{
		"employee_number":    employee.EmployeeNumber,
		"full_name":          employee.FullName,
		"email":              employee.Email,
		"phone":              employee.Phone,
		"birth_place":        employee.BirthPlace,
		"birth_date":         employee.BirthDate,
		"gender":             employee.Gender,
		"marital_status":     employee.MaritalStatus,
		"religion":           employee.Religion,
		"join_date":          employee.JoinDate,
		"probation_end_date": employee.ProbationEndDate,
		"user_id":            employee.UserID,
	}

	if sensitive {
		values["national_id"] = employee.NationalID
		values["tax_id"] = employee.TaxID
		values["bpjs_employment_no"] = employee.BpjsEmploymentNo
		values["bpjs_health_no"] = employee.BpjsHealthNo
	}

	return resource.Form(fmt.Sprintf("/employees/%d", employee.ID), "put", fields, values, false)
}

func Update(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := access.AuthorizeEmployee(r, rbac.EmployeeUpdate, employee.ID); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateEmployee]()
	if err != nil {
		return web.Fail(err)
	}

	sensitive, err := canSensitive(r, employee.ID)
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"employee_number":    form.EmployeeNumber,
		"full_name":          form.FullName,
		"email":              form.Email,
		"phone":              form.Phone,
		"birth_place":        form.BirthPlace,
		"birth_date":         form.BirthDate,
		"gender":             form.Gender,
		"marital_status":     form.MaritalStatus,
		"religion":           form.Religion,
		"join_date":          form.JoinDate,
		"probation_end_date": form.ProbationEndDate,
		"user_id":            form.UserID,
	}

	if sensitive {
		values["national_id"] = form.NationalID
		values["tax_id"] = form.TaxID
		values["bpjs_employment_no"] = form.BpjsEmploymentNo
		values["bpjs_health_no"] = form.BpjsHealthNo
	}

	before := employee

	if err := model.Update(r, &employee, values); err != nil {
		return web.Fail(err)
	}

	if err := audit.Updated(r, "employee.updated", "employee", employee.ID, before, employee); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Data karyawan berhasil diperbarui.")

	return web.Redirect(fmt.Sprintf("/employees/%d", employee.ID))
}
