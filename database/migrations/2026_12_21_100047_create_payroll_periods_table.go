package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPayrollPeriodsTable(ctx context.Context) error {
	return schema.Create(ctx, "payroll_periods", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.String("code")
		table.String("name")
		table.Date("period_start")
		table.Date("period_end")
		table.Date("payment_date").Nullable()
		table.Date("attendance_cutoff_start").Nullable()
		table.Date("attendance_cutoff_end").Nullable()
		table.String("status").Default("open")
		table.TimestampsTZ()

		table.Unique("company_id", "code")
		table.Index("company_id", "period_start")
	})
}
