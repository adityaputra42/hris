package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApprovalWorkflowsTable(ctx context.Context) error {
	return schema.Create(ctx, "approval_workflows", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.String("code")
		table.String("name")
		table.String("request_type")
		table.Text("description").Nullable()
		table.JSONB("conditions").Nullable()
		table.Integer("priority").Default(0)
		table.Date("effective_from")
		table.Date("effective_to").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("company_id", "code")
		table.Index("company_id", "request_type", "is_active")
	})
}
