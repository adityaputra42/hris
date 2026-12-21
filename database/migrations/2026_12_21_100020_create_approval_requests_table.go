package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApprovalRequestsTable(ctx context.Context) error {
	return schema.Create(ctx, "approval_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("workflow_id").References("approval_workflows")
		table.String("request_type")
		table.String("subject_type")
		table.ForeignID("subject_id")
		table.Integer("attempt").Default(1)
		table.ForeignID("requester_employee_id").References("employees")
		table.ForeignID("requested_by_user_id").Nullable().References("users")
		table.String("status").Default("pending")
		table.Integer("current_step_order").Default(1)
		table.JSONB("payload").Nullable()
		table.TimestampTZ("submitted_at")
		table.TimestampTZ("completed_at").Nullable()
		table.Integer("row_version").Default(0)
		table.TimestampsTZ()

		table.Unique("subject_type", "subject_id", "attempt")
		table.Index("company_id", "status")
		table.Index("requester_employee_id", "status")
	})
}
