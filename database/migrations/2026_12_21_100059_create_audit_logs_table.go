package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Nullable().Constrained()
		table.ForeignID("user_id").Nullable().Constrained()
		table.String("action")
		table.String("auditable_type")
		table.ForeignID("auditable_id").Nullable()
		table.JSONB("old_values").Nullable()
		table.JSONB("new_values").Nullable()
		table.String("ip_address").Nullable()
		table.Text("user_agent").Nullable()
		table.String("request_id").Nullable()
		table.TimestampsTZ()

		table.Index("auditable_type", "auditable_id")
		table.Index("user_id", "created_at")
		table.Index("company_id", "created_at")
	})
}
