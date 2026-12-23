package employeeassignments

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

var (
	changeTypes = []string{"promotion", "transfer", "status_change", "manager_change", "correction"}
	statuses    = []string{"active", "probation", "suspended"}
)

type Assign struct {
	ChangeType       string    `json:"change_type"`
	EffectiveDate    date.Date `json:"effective_date"`
	EmploymentStatus string    `json:"employment_status"`
	BranchID         *int64    `json:"branch_id"`
	DepartmentID     *int64    `json:"department_id"`
	PositionID       *int64    `json:"position_id"`
	EmploymentTypeID *int64    `json:"employment_type_id"`
	ManagerID        *int64    `json:"manager_id"`
	Reason           *string   `json:"reason"`
}

func (f *Assign) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ChangeType, rule.Required, rule.In(changeTypes...)),
		rule.Field(&f.EffectiveDate, rule.Required),
		rule.Field(&f.EmploymentStatus, rule.Required, rule.In(statuses...)),
		rule.Field(&f.BranchID, model.Exists[models.Branch]()),
		rule.Field(&f.DepartmentID, model.Exists[models.Department]()),
		rule.Field(&f.PositionID, model.Exists[models.Position]()),
		rule.Field(&f.EmploymentTypeID, model.Exists[models.EmploymentType]()),
		rule.Field(&f.ManagerID, model.Exists[models.Employee]()),
		rule.Field(&f.Reason, rule.Max(1000)),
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

	form, err := r.Validate[Assign]()
	if err != nil {
		return web.Fail(err)
	}

	if employee.EmploymentStatus == "resigned" || employee.EmploymentStatus == "terminated" {
		return web.Invalid("employment_status", "Karyawan sudah tidak aktif.")
	}

	if form.EffectiveDate.After(date.Of(date.Now(r))) {
		return web.Invalid("effective_date", "Tanggal efektif tidak boleh di masa depan.")
	}

	if form.ManagerID != nil && *form.ManagerID == employee.ID {
		return web.Invalid("manager_id", "Karyawan tidak boleh menjadi atasan dirinya sendiri.")
	}

	latest, err := model.Query[models.EmployeeHistory]().
		WhereEq("employee_id", employee.ID).
		OrderByDesc("effective_date").
		First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	if err == nil && form.EffectiveDate.Before(latest.EffectiveDate) {
		return web.Invalid("effective_date", "Tanggal efektif tidak boleh lebih awal dari perubahan terakhir.")
	}

	before := employee
	actor := models.CurrentUser(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, &employee, db.Values{
			"employment_status":  form.EmploymentStatus,
			"branch_id":          form.BranchID,
			"department_id":      form.DepartmentID,
			"position_id":        form.PositionID,
			"employment_type_id": form.EmploymentTypeID,
			"manager_id":         form.ManagerID,
		})
		if err != nil {
			return err
		}

		return model.Create(ctx, &models.EmployeeHistory{
			EmployeeID:       employee.ID,
			ChangeType:       form.ChangeType,
			EffectiveDate:    form.EffectiveDate,
			BranchID:         form.BranchID,
			DepartmentID:     form.DepartmentID,
			PositionID:       form.PositionID,
			EmploymentTypeID: form.EmploymentTypeID,
			ManagerID:        form.ManagerID,
			EmploymentStatus: &form.EmploymentStatus,
			Reason:           form.Reason,
			ChangedByUserID:  &actor.ID,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Updated(r, "employee.assignment_changed", "employee", employee.ID, before, employee); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Perubahan kepegawaian dicatat.")

	return web.Back()
}
