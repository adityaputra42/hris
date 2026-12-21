package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPerformanceReviewsTable(ctx context.Context) error {
	return schema.Create(ctx, "performance_reviews", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("performance_period_id").Constrained()
		table.ForeignID("employee_id").Constrained()
		table.ForeignID("reviewer_employee_id").Nullable().References("employees")
		table.String("status").Default("not_started")
		table.Decimal("self_score", 6, 2).Nullable()
		table.Decimal("manager_score", 6, 2).Nullable()
		table.Decimal("final_score", 6, 2).Nullable()
		table.String("rating").Nullable()
		table.Text("self_comment").Nullable()
		table.Text("manager_comment").Nullable()
		table.TimestampTZ("self_submitted_at").Nullable()
		table.TimestampTZ("manager_submitted_at").Nullable()
		table.TimestampTZ("finalized_at").Nullable()
		table.ForeignID("finalized_by_user_id").Nullable().References("users")
		table.TimestampsTZ()

		table.Unique("performance_period_id", "employee_id")
		table.Index("reviewer_employee_id")
	})
}
