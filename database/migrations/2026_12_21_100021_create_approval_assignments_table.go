package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApprovalAssignmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "approval_assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("request_id").References("approval_requests")
		table.ForeignID("step_id").References("approval_workflow_steps")
		table.ForeignID("approver_user_id").References("users")
		table.String("status").Default("pending")
		table.ForeignID("reassigned_from_user_id").Nullable().References("users")
		table.TimestampTZ("resolved_at").Nullable()
		table.TimestampsTZ()

		table.Unique("request_id", "step_id", "approver_user_id")
		table.Index("approver_user_id", "status")
	})
}
