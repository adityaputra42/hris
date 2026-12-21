package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPerformanceCriteriaTable(ctx context.Context) error {
	return schema.Create(ctx, "performance_criteria", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("performance_period_id").Nullable().Constrained()
		table.ForeignID("department_id").Nullable().Constrained()
		table.ForeignID("position_id").Nullable().Constrained()
		table.String("code")
		table.String("name")
		table.Text("description").Nullable()
		table.String("category").Default("kpi")
		table.Decimal("weight", 5, 2)
		table.Decimal("target_value", 15, 2).Nullable()
		table.String("unit").Nullable()
		table.Decimal("max_score", 5, 2).Default(5)
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("company_id", "code")
		table.Index("performance_period_id")
	})
}
