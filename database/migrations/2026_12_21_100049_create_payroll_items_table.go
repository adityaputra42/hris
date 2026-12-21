package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPayrollItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "payroll_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("payroll_run_id").Constrained()
		table.ForeignID("employee_id").Constrained()
		table.Decimal("gross_income", 15, 2).Default(0)
		table.Decimal("total_deductions", 15, 2).Default(0)
		table.Decimal("net_pay", 15, 2).Default(0)
		table.Integer("working_days").Default(0)
		table.Integer("present_days").Default(0)
		table.Integer("absent_days").Default(0)
		table.JSONB("employee_snapshot").Nullable()
		table.JSONB("salary_snapshot").Nullable()
		table.String("status").Default("calculated")
		table.String("payslip_path").Nullable()
		table.TimestampTZ("payslip_generated_at").Nullable()
		table.TimestampsTZ()

		table.Unique("payroll_run_id", "employee_id")
		table.Index("employee_id")
	})
}
