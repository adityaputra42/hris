package employeeterminations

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
	"app/models"
	"app/support/rbac"
)

var types = []string{"resigned", "terminated", "contract_ended", "retired"}

type Terminate struct {
	Type            string    `json:"type"`
	TerminationDate date.Date `json:"termination_date"`
	Reason          *string   `json:"reason"`
}

func (f *Terminate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(types...)),
		rule.Field(&f.TerminationDate, rule.Required),
		rule.Field(&f.Reason, rule.Max(1000)),
	)
}

func Store(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := access.AuthorizeEmployee(r, rbac.EmployeeTerminate, employee.ID); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Terminate]()
	if err != nil {
		return web.Fail(err)
	}

	if employee.EmploymentStatus == "resigned" || employee.EmploymentStatus == "terminated" {
		return web.Invalid("type", "Karyawan sudah diterminasi.")
	}

	if form.TerminationDate.After(date.Of(date.Now(r))) {
		return web.Invalid("termination_date", "Tanggal terminasi tidak boleh di masa depan.")
	}

	status := "terminated"
	if form.Type == "resigned" {
		status = "resigned"
	}

	before := employee
	actor := models.CurrentUser(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, &employee, db.Values{
			"employment_status":  status,
			"termination_date":   form.TerminationDate,
			"termination_type":   form.Type,
			"termination_reason": form.Reason,
		})
		if err != nil {
			return err
		}

		err = model.Create(ctx, &models.EmployeeHistory{
			EmployeeID:       employee.ID,
			ChangeType:       "termination",
			EffectiveDate:    form.TerminationDate,
			EmploymentStatus: &status,
			Reason:           form.Reason,
			ChangedByUserID:  &actor.ID,
		})
		if err != nil {
			return err
		}

		if employee.UserID == nil || *employee.UserID == actor.ID {
			return nil
		}

		_, err = db.Table("users").WhereEq("id", *employee.UserID).Update(ctx, db.Values{"is_active": false})

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Updated(r, "employee.terminated", "employee", employee.ID, before, employee); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Karyawan diterminasi.")

	return web.Back()
}
