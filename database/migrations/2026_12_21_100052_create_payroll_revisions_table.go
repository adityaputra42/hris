package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPayrollRevisionsTable(ctx context.Context) error {
	return schema.Create(ctx, "payroll_revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("payroll_run_id").Constrained()
		table.ForeignID("previous_run_id").References("payroll_runs")
		table.Text("reason")
		table.JSONB("diff_summary").Nullable()
		table.ForeignID("revised_by_user_id").Nullable().References("users")
		table.ForeignID("approval_request_id").Nullable().Constrained()
		table.TimestampsTZ()

		table.Index("payroll_run_id")
		table.Index("previous_run_id")
	})
}
