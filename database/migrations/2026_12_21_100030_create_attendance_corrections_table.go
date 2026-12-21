package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttendanceCorrectionsTable(ctx context.Context) error {
	return schema.Create(ctx, "attendance_corrections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.Date("work_date")
		table.TimestampTZ("original_clock_in_at").Nullable()
		table.TimestampTZ("original_clock_out_at").Nullable()
		table.TimestampTZ("requested_clock_in_at").Nullable()
		table.TimestampTZ("requested_clock_out_at").Nullable()
		table.Text("reason")
		table.String("attachment_path").Nullable()
		table.String("status").Default("pending")
		table.ForeignID("approval_request_id").Nullable().Constrained()
		table.TimestampTZ("applied_at").Nullable()
		table.TimestampTZ("decided_at").Nullable()
		table.TimestampsTZ()

		table.Index("employee_id", "work_date")
		table.Index("status")
	})
}
