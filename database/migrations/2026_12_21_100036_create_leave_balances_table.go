package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeaveBalancesTable(ctx context.Context) error {
	return schema.Create(ctx, "leave_balances", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.ForeignID("leave_type_id").Constrained()
		table.Date("period_start")
		table.Date("period_end")
		table.Decimal("balance", 8, 2).Default(0)
		table.Decimal("reserved", 8, 2).Default(0)
		table.Integer("version").Default(0)
		table.TimestampsTZ()

		table.Unique("employee_id", "leave_type_id", "period_start")
	})
}
