package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPerformancePeriodsTable(ctx context.Context) error {
	return schema.Create(ctx, "performance_periods", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.String("name")
		table.Date("period_start")
		table.Date("period_end")
		table.Date("self_assessment_due").Nullable()
		table.Date("manager_assessment_due").Nullable()
		table.String("status").Default("draft")
		table.TimestampsTZ()

		table.Unique("company_id", "name")
	})
}
