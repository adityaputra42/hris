package company

import (
	"go.laravel.com/auth"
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
	"app/policies"
	"app/support/rbac"
)

var resource = master.Resource{
	Title:      "Perusahaan",
	Singular:   "Perusahaan",
	Path:       "/company",
	Permission: rbac.CompanyManage,
}

var fields = []master.Field{
	{Name: "code", Label: "Kode", Type: "text"},
	{Name: "legal_name", Label: "Nama badan hukum", Type: "text"},
	{Name: "name", Label: "Nama tampilan", Type: "text"},
	{Name: "tax_number", Label: "NPWP", Type: "text"},
	{Name: "email", Label: "Email", Type: "text"},
	{Name: "phone", Label: "Telepon", Type: "text"},
	{Name: "address", Label: "Alamat", Type: "textarea"},
	{Name: "timezone", Label: "Zona waktu", Type: "text", Hint: "Contoh: Asia/Jakarta"},
	{Name: "currency", Label: "Mata uang", Type: "text", Hint: "Kode 3 huruf, contoh: IDR"},
}

type Form struct {
	Code      string  `json:"code" transform:"uppercase"`
	LegalName string  `json:"legal_name"`
	Name      string  `json:"name"`
	TaxNumber *string `json:"tax_number"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
	Address   *string `json:"address"`
	Timezone  string  `json:"timezone"`
	Currency  string  `json:"currency" transform:"uppercase"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	company, err := org.Company(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(50), model.Unique[models.Company]("code").Ignore(company.ID)),
		rule.Field(&f.LegalName, rule.Required, rule.Max(255)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.TaxNumber, rule.Max(50)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Timezone, rule.Required, rule.Max(100)),
		rule.Field(&f.Currency, rule.Required, rule.Size(3)),
	), nil
}

func Edit(r *web.Request) *web.Response {
	company, err := org.Company(r)
	if err != nil {
		return web.Fail(err)
	}

	canManage, err := auth.Can(r, policies.Can(rbac.CompanyManage))
	if err != nil {
		return web.Fail(err)
	}

	values := map[string]any{
		"code":       company.Code,
		"legal_name": company.LegalName,
		"name":       company.Name,
		"tax_number": company.TaxNumber,
		"email":      company.Email,
		"phone":      company.Phone,
		"address":    company.Address,
		"timezone":   company.Timezone,
		"currency":   company.Currency,
	}

	return resource.Form("/company", "put", fields, values, !canManage)
}

func Update(r *web.Request) *web.Response {
	company, err := org.Company(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	before := company

	err = model.Update(r, &company, db.Values{
		"code":       form.Code,
		"legal_name": form.LegalName,
		"name":       form.Name,
		"tax_number": form.TaxNumber,
		"email":      form.Email,
		"phone":      form.Phone,
		"address":    form.Address,
		"timezone":   form.Timezone,
		"currency":   form.Currency,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Updated(r, "company.updated", "company", company.ID, before, company); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Data perusahaan berhasil diperbarui.")

	return web.Back()
}
