package departments

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/master"
	"app/models"
	"app/org"
	"app/support/rbac"
)

var resource = master.Resource{
	Title:      "Departemen",
	Singular:   "Departemen",
	Path:       "/departments",
	Permission: rbac.DepartmentManage,
	Columns: []master.Column{
		{Key: "code", Label: "Kode", Type: "text"},
		{Key: "name", Label: "Nama", Type: "text"},
		{Key: "branch_name", Label: "Cabang", Type: "text"},
		{Key: "parent_name", Label: "Induk", Type: "text"},
		{Key: "is_active", Label: "Status", Type: "bool"},
	},
}

type Form struct {
	Code        string  `json:"code" transform:"uppercase"`
	Name        string  `json:"name"`
	BranchID    *int64  `json:"branch_id"`
	ParentID    *int64  `json:"parent_id"`
	ManagerID   *int64  `json:"manager_id"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	companyID, err := org.CompanyID(r)
	if err != nil {
		return validation.Rules{}, err
	}

	unique := model.Unique[models.Department]("code").Where("company_id", companyID)
	if id, ok := master.RouteID(r, "department"); ok {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(50), unique),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.BranchID, model.Exists[models.Branch]()),
		rule.Field(&f.ParentID, model.Exists[models.Department]()),
		rule.Field(&f.ManagerID, model.Exists[models.Employee]()),
		rule.Field(&f.Description, rule.Max(1000)),
	), nil
}

func fields(r *web.Request, exceptID int64) ([]master.Field, error) {
	branches, err := model.Query[models.Branch]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	departments, err := model.Query[models.Department]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	branchOptions := make([]master.Option, 0, len(branches))
	for _, branch := range branches {
		branchOptions = append(branchOptions, master.Option{Value: branch.ID, Label: branch.Name})
	}

	parentOptions := make([]master.Option, 0, len(departments))
	for _, department := range departments {
		if department.ID != exceptID {
			parentOptions = append(parentOptions, master.Option{Value: department.ID, Label: department.Name})
		}
	}

	people, err := model.Query[models.Employee]().WhereEq("employment_status", "active").OrderBy("full_name").Get(r)
	if err != nil {
		return nil, err
	}

	managerOptions := make([]master.Option, 0, len(people))
	for _, person := range people {
		managerOptions = append(managerOptions, master.Option{Value: person.ID, Label: person.FullName})
	}

	return []master.Field{
		{Name: "code", Label: "Kode", Type: "text"},
		{Name: "name", Label: "Nama", Type: "text"},
		{Name: "branch_id", Label: "Cabang", Type: "select", Options: branchOptions},
		{Name: "parent_id", Label: "Departemen induk", Type: "select", Options: parentOptions},
		{Name: "manager_id", Label: "Manager departemen", Type: "select", Options: managerOptions,
			Hint: "Menentukan cakupan data Department Manager."},
		{Name: "description", Label: "Deskripsi", Type: "textarea"},
		{Name: "is_active", Label: "Aktif", Type: "checkbox"},
	}, nil
}

func Index(r *web.Request) *web.Response {
	departments, err := model.Query[models.Department]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	branches, err := model.Query[models.Branch]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	branchNames := make(map[int64]string, len(branches))
	for _, branch := range branches {
		branchNames[branch.ID] = branch.Name
	}

	departmentNames := make(map[int64]string, len(departments))
	for _, department := range departments {
		departmentNames[department.ID] = department.Name
	}

	rows := make([]map[string]any, len(departments))
	for i, department := range departments {
		row := map[string]any{
			"id":        department.ID,
			"code":      department.Code,
			"name":      department.Name,
			"is_active": department.IsActive,
		}

		if department.BranchID != nil {
			row["branch_name"] = branchNames[*department.BranchID]
		}

		if department.ParentID != nil {
			row["parent_name"] = departmentNames[*department.ParentID]
		}

		rows[i] = row
	}

	return resource.Index(rows)
}

func Create(r *web.Request) *web.Response {
	options, err := fields(r, 0)
	if err != nil {
		return web.Fail(err)
	}

	return resource.Form("/departments", "post", options, map[string]any{"is_active": true}, false)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	companyID, err := org.CompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	department := models.Department{
		CompanyID:   companyID,
		BranchID:    form.BranchID,
		ParentID:    form.ParentID,
		Code:        form.Code,
		Name:        form.Name,
		Description: form.Description,
		IsActive:    form.IsActive,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &department); err != nil {
			return err
		}

		return assignManager(ctx, department.ID, form.ManagerID)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Created(r, "department.created", "department", department.ID, department); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Departemen berhasil ditambahkan.")

	return web.RedirectRoute("departments.index")
}

func Edit(r *web.Request) *web.Response {
	department, err := model.FromRoute[models.Department](r)
	if err != nil {
		return web.Fail(err)
	}

	options, err := fields(r, department.ID)
	if err != nil {
		return web.Fail(err)
	}

	manager, err := currentManager(r, department.ID)
	if err != nil {
		return web.Fail(err)
	}

	var managerID *int64
	if manager != nil {
		managerID = &manager.EmployeeID
	}

	values := map[string]any{
		"manager_id":  managerID,
		"code":        department.Code,
		"name":        department.Name,
		"branch_id":   department.BranchID,
		"parent_id":   department.ParentID,
		"description": department.Description,
		"is_active":   department.IsActive,
	}

	return resource.Form("/departments/"+r.PathValue("department"), "put", options, values, false)
}

func Update(r *web.Request) *web.Response {
	department, err := model.FromRoute[models.Department](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if form.ParentID != nil && *form.ParentID == department.ID {
		return web.Invalid("parent_id", "Departemen tidak boleh menjadi induk dirinya sendiri.")
	}

	before := department

	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, &department, db.Values{
			"code":        form.Code,
			"name":        form.Name,
			"branch_id":   form.BranchID,
			"parent_id":   form.ParentID,
			"description": form.Description,
			"is_active":   form.IsActive,
		})
		if err != nil {
			return err
		}

		return assignManager(ctx, department.ID, form.ManagerID)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Updated(r, "department.updated", "department", department.ID, before, department); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Departemen berhasil diperbarui.")

	return web.RedirectRoute("departments.index")
}

func currentManager(ctx context.Context, departmentID int64) (*models.DepartmentManager, error) {
	manager, err := model.Query[models.DepartmentManager]().
		WhereEq("department_id", departmentID).
		WhereEq("is_acting", false).
		WhereNull("ends_on").
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &manager, nil
}

func assignManager(ctx context.Context, departmentID int64, employeeID *int64) error {
	current, err := currentManager(ctx, departmentID)
	if err != nil {
		return err
	}

	if current == nil && employeeID == nil {
		return nil
	}

	if current != nil && employeeID != nil && current.EmployeeID == *employeeID {
		return nil
	}

	today := date.Of(date.Now(ctx))

	if current != nil {
		if err := model.Update(ctx, current, db.Values{"ends_on": today}); err != nil {
			return err
		}
	}

	if employeeID == nil {
		return nil
	}

	return model.Create(ctx, &models.DepartmentManager{
		DepartmentID: departmentID,
		EmployeeID:   *employeeID,
		StartsOn:     today,
	})
}
