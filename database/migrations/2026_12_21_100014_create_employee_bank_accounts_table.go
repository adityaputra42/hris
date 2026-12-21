package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployeeBankAccountsTable(ctx context.Context) error {
	return schema.Create(ctx, "employee_bank_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.String("bank_name")
		table.String("account_number")
		table.String("account_holder")
		table.String("branch_name").Nullable()
		table.Boolean("is_primary").Default(false)
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("employee_id", "account_number")
	})
}
