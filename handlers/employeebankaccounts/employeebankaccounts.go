package employeebankaccounts

import (
	"context"

	"go.laravel.com/auth"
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
	"app/support/rbac"
)

type StoreAccount struct {
	BankName      string  `json:"bank_name"`
	AccountNumber string  `json:"account_number"`
	AccountHolder string  `json:"account_holder"`
	BranchName    *string `json:"branch_name"`
	IsPrimary     bool    `json:"is_primary"`
}

func (f *StoreAccount) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.EmployeeBankAccount]("account_number")
	if id, ok := master.RouteID(r, "employee"); ok {
		unique = unique.Where("employee_id", id)
	}

	return validation.For(f,
		rule.Field(&f.BankName, rule.Required, rule.Max(255)),
		rule.Field(&f.AccountNumber, rule.Required, rule.Max(100), unique),
		rule.Field(&f.AccountHolder, rule.Required, rule.Max(255)),
		rule.Field(&f.BranchName, rule.Max(255)),
	), nil
}

func authorize(r *web.Request, employeeID int64) error {
	if err := access.AuthorizeEmployee(r, rbac.EmployeeUpdate, employeeID); err != nil {
		return err
	}

	return access.AuthorizeEmployee(r, rbac.EmployeeViewSensitive, employeeID)
}

func Store(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := authorize(r, employee.ID); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreAccount]()
	if err != nil {
		return web.Fail(err)
	}

	account := models.EmployeeBankAccount{
		EmployeeID:    employee.ID,
		BankName:      form.BankName,
		AccountNumber: form.AccountNumber,
		AccountHolder: form.AccountHolder,
		BranchName:    form.BranchName,
		IsPrimary:     form.IsPrimary,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if form.IsPrimary {
			_, err := db.Table("employee_bank_accounts").
				WhereEq("employee_id", employee.ID).
				Update(ctx, db.Values{"is_primary": false})
			if err != nil {
				return err
			}
		}

		return model.Create(ctx, &account)
	})
	if err != nil {
		return web.Fail(err)
	}

	err = audit.Event(r, "employee.bank_account_added", "employee", employee.ID, map[string]any{"bank": form.BankName})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Rekening bank ditambahkan.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	account, err := model.FromRoute[models.EmployeeBankAccount](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := authorize(r, account.EmployeeID); err != nil {
		return web.Fail(auth.Deny("Anda tidak berwenang mengubah rekening ini."))
	}

	if err := model.Delete(r, &account); err != nil {
		return web.Fail(err)
	}

	err = audit.Event(r, "employee.bank_account_removed", "employee", account.EmployeeID, map[string]any{"bank": account.BankName})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Rekening bank dihapus.")

	return web.Back()
}
