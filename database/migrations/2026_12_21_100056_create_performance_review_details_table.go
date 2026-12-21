package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPerformanceReviewDetailsTable(ctx context.Context) error {
	return schema.Create(ctx, "performance_review_details", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("review_id").References("performance_reviews").CascadeOnDelete()
		table.ForeignID("criteria_id").References("performance_criteria")
		table.Decimal("weight", 5, 2)
		table.Decimal("actual_value", 15, 2).Nullable()
		table.Decimal("self_score", 6, 2).Nullable()
		table.Decimal("manager_score", 6, 2).Nullable()
		table.Decimal("final_score", 6, 2).Nullable()
		table.Text("self_comment").Nullable()
		table.Text("manager_comment").Nullable()
		table.TimestampsTZ()

		table.Unique("review_id", "criteria_id")
	})
}
