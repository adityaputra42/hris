package employmenttypes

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
	Title:      "Tipe Kepegawaian",
	Singular:   "Tipe Kepegawaian",
	Path:       "/employment-types",
	Permission: rbac.EmploymentTypeManage,
	Columns: []master.Column{
		{Key: "code", Label: "Kode", Type: "text"},
		{Key: "name", Label: "Nama", Type: "text"},
		{Key: "is_active", Label: "Status", Type: "bool"},
	},
}

var fields = []master.Field{
	{Name: "code", Label: "Kode", Type: "text"},
	{Name: "name", Label: "Nama", Type: "text"},
	{Name: "description", Label: "Deskripsi", Type: "textarea"},
	{Name: "is_active", Label: "Aktif", Type: "checkbox"},
}

type Form struct {
	Code        string  `json:"code" transform:"uppercase"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	companyID, err := org.CompanyID(r)
	if err != nil {
		return validation.Rules{}, err
	}

	unique := model.Unique[models.EmploymentType]("code").Where("company_id", companyID)
	if id, ok := master.RouteID(r, "employment_type"); ok {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(50), unique),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(1000)),
	), nil
}

func Index(r *web.Request) *web.Response {
	rows, err := model.Query[models.EmploymentType]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return resource.Index(rows)
}

func Create(r *web.Request) *web.Response {
	return resource.Form("/employment-types", "post", fields, map[string]any{"is_active": true}, false)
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

	item := models.EmploymentType{
		CompanyID:   companyID,
		Code:        form.Code,
		Name:        form.Name,
		Description: form.Description,
		IsActive:    form.IsActive,
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	if err := audit.Created(r, "employment_type.created", "employment_type", item.ID, item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tipe kepegawaian berhasil ditambahkan.")

	return web.RedirectRoute("employment-types.index")
}

func Edit(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.EmploymentType](r)
	if err != nil {
		return web.Fail(err)
	}

	values := map[string]any{
		"code":        item.Code,
		"name":        item.Name,
		"description": item.Description,
		"is_active":   item.IsActive,
	}

	return resource.Form("/employment-types/"+r.PathValue("employment_type"), "put", fields, values, false)
}

func Update(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.EmploymentType](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	before := item

	err = model.Update(r, &item, db.Values{
		"code":        form.Code,
		"name":        form.Name,
		"description": form.Description,
		"is_active":   form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Updated(r, "employment_type.updated", "employment_type", item.ID, before, item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tipe kepegawaian berhasil diperbarui.")

	return web.RedirectRoute("employment-types.index")
}
