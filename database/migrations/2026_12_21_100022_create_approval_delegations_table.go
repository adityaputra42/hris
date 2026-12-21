package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApprovalDelegationsTable(ctx context.Context) error {
	return schema.Create(ctx, "approval_delegations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("delegator_user_id").References("users")
		table.ForeignID("delegate_user_id").References("users")
		table.String("request_type").Nullable()
		table.TimestampTZ("starts_at")
		table.TimestampTZ("ends_at")
		table.Text("reason").Nullable()
		table.TimestampTZ("revoked_at").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Index("delegate_user_id", "is_active")
		table.Index("delegator_user_id")
	})
}
