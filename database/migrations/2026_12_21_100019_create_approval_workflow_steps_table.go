package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApprovalWorkflowStepsTable(ctx context.Context) error {
	return schema.Create(ctx, "approval_workflow_steps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workflow_id").References("approval_workflows").CascadeOnDelete()
		table.Integer("step_order")
		table.String("name")
		table.String("approver_type")
		table.ForeignID("approver_role_id").Nullable().References("roles")
		table.ForeignID("approver_user_id").Nullable().References("users")
		table.ForeignID("approver_position_id").Nullable().References("positions")
		table.Integer("levels_up").Default(1)
		table.String("approval_mode").Default("any")
		table.Integer("min_approvals").Default(1)
		table.Boolean("skip_if_self").Default(true)
		table.Integer("sla_hours").Nullable()
		table.TimestampsTZ()

		table.Unique("workflow_id", "step_order")
	})
}
