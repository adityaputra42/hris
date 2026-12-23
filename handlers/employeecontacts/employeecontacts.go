package employeecontacts

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
	"app/support/rbac"
)

type StoreContact struct {
	Name         string  `json:"name"`
	Relationship string  `json:"relationship"`
	Phone        string  `json:"phone"`
	Address      *string `json:"address"`
	IsPrimary    bool    `json:"is_primary"`
}

func (f *StoreContact) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Relationship, rule.Required, rule.Max(100)),
		rule.Field(&f.Phone, rule.Required, rule.Max(50)),
		rule.Field(&f.Address, rule.Max(1000)),
	)
}

func Store(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := access.AuthorizeEmployee(r, rbac.EmployeeUpdate, employee.ID); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreContact]()
	if err != nil {
		return web.Fail(err)
	}

	contact := models.EmployeeEmergencyContact{
		EmployeeID:   employee.ID,
		Name:         form.Name,
		Relationship: form.Relationship,
		Phone:        form.Phone,
		Address:      form.Address,
		IsPrimary:    form.IsPrimary,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if form.IsPrimary {
			_, err := db.Table("employee_emergency_contacts").
				WhereEq("employee_id", employee.ID).
				Update(ctx, db.Values{"is_primary": false})
			if err != nil {
				return err
			}
		}

		return model.Create(ctx, &contact)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Event(r, "employee.contact_added", "employee", employee.ID, nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kontak darurat ditambahkan.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.EmployeeEmergencyContact](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := access.AuthorizeEmployee(r, rbac.EmployeeUpdate, contact.EmployeeID); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &contact); err != nil {
		return web.Fail(err)
	}

	if err := audit.Event(r, "employee.contact_removed", "employee", contact.EmployeeID, nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kontak darurat dihapus.")

	return web.Back()
}
