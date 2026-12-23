package branches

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
	Title:      "Cabang",
	Singular:   "Cabang",
	Path:       "/branches",
	Permission: rbac.BranchManage,
	Columns: []master.Column{
		{Key: "code", Label: "Kode", Type: "text"},
		{Key: "name", Label: "Nama", Type: "text"},
		{Key: "city", Label: "Kota", Type: "text"},
		{Key: "is_active", Label: "Status", Type: "bool"},
	},
}

var fields = []master.Field{
	{Name: "code", Label: "Kode", Type: "text"},
	{Name: "name", Label: "Nama", Type: "text"},
	{Name: "city", Label: "Kota", Type: "text"},
	{Name: "province", Label: "Provinsi", Type: "text"},
	{Name: "phone", Label: "Telepon", Type: "text"},
	{Name: "address", Label: "Alamat", Type: "textarea"},
	{Name: "is_active", Label: "Aktif", Type: "checkbox"},
}

type Form struct {
	Code     string  `json:"code" transform:"uppercase"`
	Name     string  `json:"name"`
	City     *string `json:"city"`
	Province *string `json:"province"`
	Phone    *string `json:"phone"`
	Address  *string `json:"address"`
	IsActive bool    `json:"is_active"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	companyID, err := org.CompanyID(r)
	if err != nil {
		return validation.Rules{}, err
	}

	unique := model.Unique[models.Branch]("code").Where("company_id", companyID)
	if id, ok := master.RouteID(r, "branch"); ok {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(50), unique),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
		rule.Field(&f.Province, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
	), nil
}

func Index(r *web.Request) *web.Response {
	rows, err := model.Query[models.Branch]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return resource.Index(rows)
}

func Create(r *web.Request) *web.Response {
	return resource.Form("/branches", "post", fields, map[string]any{"is_active": true}, false)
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

	branch := models.Branch{
		CompanyID: companyID,
		Code:      form.Code,
		Name:      form.Name,
		City:      form.City,
		Province:  form.Province,
		Phone:     form.Phone,
		Address:   form.Address,
		IsActive:  form.IsActive,
	}
	if err := model.Create(r, &branch); err != nil {
		return web.Fail(err)
	}

	if err := audit.Created(r, "branch.created", "branch", branch.ID, branch); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cabang berhasil ditambahkan.")

	return web.RedirectRoute("branches.index")
}

func Edit(r *web.Request) *web.Response {
	branch, err := model.FromRoute[models.Branch](r)
	if err != nil {
		return web.Fail(err)
	}

	values := map[string]any{
		"code":      branch.Code,
		"name":      branch.Name,
		"city":      branch.City,
		"province":  branch.Province,
		"phone":     branch.Phone,
		"address":   branch.Address,
		"is_active": branch.IsActive,
	}

	return resource.Form("/branches/"+r.PathValue("branch"), "put", fields, values, false)
}

func Update(r *web.Request) *web.Response {
	branch, err := model.FromRoute[models.Branch](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	before := branch

	err = model.Update(r, &branch, db.Values{
		"code":      form.Code,
		"name":      form.Name,
		"city":      form.City,
		"province":  form.Province,
		"phone":     form.Phone,
		"address":   form.Address,
		"is_active": form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Updated(r, "branch.updated", "branch", branch.ID, before, branch); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cabang berhasil diperbarui.")

	return web.RedirectRoute("branches.index")
}
