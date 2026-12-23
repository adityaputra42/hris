package positions

import (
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
	Title:      "Jabatan",
	Singular:   "Jabatan",
	Path:       "/positions",
	Permission: rbac.PositionManage,
	Columns: []master.Column{
		{Key: "code", Label: "Kode", Type: "text"},
		{Key: "name", Label: "Nama", Type: "text"},
		{Key: "department_name", Label: "Departemen", Type: "text"},
		{Key: "level", Label: "Level", Type: "text"},
		{Key: "is_active", Label: "Status", Type: "bool"},
	},
}

type Form struct {
	Code         string  `json:"code" transform:"uppercase"`
	Name         string  `json:"name"`
	DepartmentID *int64  `json:"department_id"`
	Level        int     `json:"level"`
	Description  *string `json:"description"`
	IsActive     bool    `json:"is_active"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	companyID, err := org.CompanyID(r)
	if err != nil {
		return validation.Rules{}, err
	}

	unique := model.Unique[models.Position]("code").Where("company_id", companyID)
	if id, ok := master.RouteID(r, "position"); ok {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(50), unique),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.DepartmentID, model.Exists[models.Department]()),
		rule.Field(&f.Level, rule.Required, rule.Between(1, 20)),
		rule.Field(&f.Description, rule.Max(1000)),
	), nil
}

func fields(r *web.Request) ([]master.Field, error) {
	departments, err := model.Query[models.Department]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	options := make([]master.Option, 0, len(departments))
	for _, department := range departments {
		options = append(options, master.Option{Value: department.ID, Label: department.Name})
	}

	return []master.Field{
		{Name: "code", Label: "Kode", Type: "text"},
		{Name: "name", Label: "Nama", Type: "text"},
		{Name: "department_id", Label: "Departemen", Type: "select", Options: options},
		{Name: "level", Label: "Level", Type: "number", Hint: "Angka 1 sampai 20; semakin besar semakin senior."},
		{Name: "description", Label: "Deskripsi", Type: "textarea"},
		{Name: "is_active", Label: "Aktif", Type: "checkbox"},
	}, nil
}

func Index(r *web.Request) *web.Response {
	positions, err := model.Query[models.Position]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	departments, err := model.Query[models.Department]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	names := make(map[int64]string, len(departments))
	for _, department := range departments {
		names[department.ID] = department.Name
	}

	rows := make([]map[string]any, len(positions))
	for i, position := range positions {
		row := map[string]any{
			"id":        position.ID,
			"code":      position.Code,
			"name":      position.Name,
			"level":     position.Level,
			"is_active": position.IsActive,
		}

		if position.DepartmentID != nil {
			row["department_name"] = names[*position.DepartmentID]
		}

		rows[i] = row
	}

	return resource.Index(rows)
}

func Create(r *web.Request) *web.Response {
	options, err := fields(r)
	if err != nil {
		return web.Fail(err)
	}

	return resource.Form("/positions", "post", options, map[string]any{"level": 1, "is_active": true}, false)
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

	position := models.Position{
		CompanyID:    companyID,
		DepartmentID: form.DepartmentID,
		Code:         form.Code,
		Name:         form.Name,
		Level:        form.Level,
		Description:  form.Description,
		IsActive:     form.IsActive,
	}
	if err := model.Create(r, &position); err != nil {
		return web.Fail(err)
	}

	if err := audit.Created(r, "position.created", "position", position.ID, position); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Jabatan berhasil ditambahkan.")

	return web.RedirectRoute("positions.index")
}

func Edit(r *web.Request) *web.Response {
	position, err := model.FromRoute[models.Position](r)
	if err != nil {
		return web.Fail(err)
	}

	options, err := fields(r)
	if err != nil {
		return web.Fail(err)
	}

	values := map[string]any{
		"code":          position.Code,
		"name":          position.Name,
		"department_id": position.DepartmentID,
		"level":         position.Level,
		"description":   position.Description,
		"is_active":     position.IsActive,
	}

	return resource.Form("/positions/"+r.PathValue("position"), "put", options, values, false)
}

func Update(r *web.Request) *web.Response {
	position, err := model.FromRoute[models.Position](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	before := position

	err = model.Update(r, &position, db.Values{
		"code":          form.Code,
		"name":          form.Name,
		"department_id": form.DepartmentID,
		"level":         form.Level,
		"description":   form.Description,
		"is_active":     form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Updated(r, "position.updated", "position", position.ID, before, position); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Jabatan berhasil diperbarui.")

	return web.RedirectRoute("positions.index")
}
