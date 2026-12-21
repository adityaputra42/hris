package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPayrollRunsTable(ctx context.Context) error {
	return schema.Create(ctx, "payroll_runs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("period_id").References("payroll_periods")
		table.String("run_type").Default("regular")
		table.String("scope").Default("company")
		table.Integer("run_number").Default(1)
		table.String("status").Default("draft")
		table.ForeignID("supersedes_run_id").Nullable().References("payroll_runs")
		table.ForeignID("approval_request_id").Nullable().Constrained()
		table.Integer("published_slot").Nullable()
		table.String("idempotency_key").Unique()
		table.Integer("employee_count").Default(0)
		table.Decimal("total_gross", 18, 2).Default(0)
		table.Decimal("total_deductions", 18, 2).Default(0)
		table.Decimal("total_net", 18, 2).Default(0)
		table.JSONB("config_snapshot").Nullable()
		table.TimestampTZ("calculated_at").Nullable()
		table.TimestampTZ("approved_at").Nullable()
		table.TimestampTZ("published_at").Nullable()
		table.ForeignID("created_by_user_id").Nullable().References("users")
		table.ForeignID("published_by_user_id").Nullable().References("users")
		table.TimestampsTZ()

		table.Unique("period_id", "run_type", "scope", "run_number")
		table.Unique("period_id", "run_type", "scope", "published_slot")
		table.Index("status")
	})
}
