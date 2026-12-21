package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPayrollAdjustmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payroll_adjustments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("employee_id").Constrained()
		table.ForeignID("payroll_period_id").References("payroll_periods")
		table.ForeignID("payroll_run_id").Nullable().Constrained()
		table.ForeignID("salary_component_id").Nullable().Constrained()
		table.String("type")
		table.String("description")
		table.Decimal("amount", 15, 2)
		table.Text("reason").Nullable()
		table.String("status").Default("pending")
		table.ForeignID("original_item_id").Nullable().References("payroll_items")
		table.ForeignID("approval_request_id").Nullable().Constrained()
		table.ForeignID("created_by_user_id").Nullable().References("users")
		table.TimestampsTZ()

		table.Index("payroll_period_id", "status")
		table.Index("employee_id")
	})
}
