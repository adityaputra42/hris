package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeaveRequestsTable(ctx context.Context) error {
	return schema.Create(ctx, "leave_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.ForeignID("leave_type_id").Constrained()
		table.Date("start_date")
		table.Date("end_date")
		table.Decimal("total_days", 6, 2)
		table.Text("reason").Nullable()
		table.String("attachment_path").Nullable()
		table.String("status").Default("pending")
		table.ForeignID("approval_request_id").Nullable().Constrained()
		table.TimestampTZ("submitted_at")
		table.TimestampTZ("decided_at").Nullable()
		table.TimestampTZ("cancelled_at").Nullable()
		table.Text("cancel_reason").Nullable()
		table.TimestampsTZ()

		table.Index("employee_id", "start_date")
		table.Index("status")
		table.Index("start_date", "end_date")
	})
}
