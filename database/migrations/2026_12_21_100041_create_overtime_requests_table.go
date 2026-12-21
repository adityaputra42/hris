package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOvertimeRequestsTable(ctx context.Context) error {
	return schema.Create(ctx, "overtime_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.Date("work_date")
		table.String("day_type").Default("workday")
		table.TimestampTZ("start_at")
		table.TimestampTZ("end_at")
		table.Integer("planned_minutes")
		table.Text("reason").Nullable()
		table.String("status").Default("pending")
		table.ForeignID("approval_request_id").Nullable().Constrained()
		table.ForeignID("requested_by_user_id").Nullable().References("users")
		table.TimestampTZ("decided_at").Nullable()
		table.TimestampTZ("cancelled_at").Nullable()
		table.TimestampsTZ()

		table.Index("employee_id", "work_date")
		table.Index("status")
	})
}
