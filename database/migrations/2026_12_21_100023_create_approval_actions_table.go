package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApprovalActionsTable(ctx context.Context) error {
	return schema.Create(ctx, "approval_actions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("request_id").References("approval_requests")
		table.ForeignID("assignment_id").References("approval_assignments")
		table.ForeignID("step_id").References("approval_workflow_steps")
		table.Integer("step_order")
		table.String("action")
		table.ForeignID("acted_by_user_id").References("users")
		table.ForeignID("on_behalf_of_user_id").Nullable().References("users")
		table.ForeignID("delegation_id").Nullable().References("approval_delegations")
		table.Text("comment").Nullable()
		table.TimestampTZ("acted_at")
		table.String("ip_address").Nullable()
		table.TimestampsTZ()

		table.Unique("assignment_id")
		table.Index("request_id", "step_order")
	})
}
