package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOvertimeRecordsTable(ctx context.Context) error {
	return schema.Create(ctx, "overtime_records", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("overtime_request_id").Nullable().Constrained()
		table.ForeignID("employee_id").Constrained()
		table.Date("work_date")
		table.String("day_type")
		table.TimestampTZ("start_at")
		table.TimestampTZ("end_at")
		table.Integer("total_minutes")
		table.Decimal("counted_hours", 6, 2)
		table.JSONB("rate_snapshot").Nullable()
		table.Decimal("amount", 15, 2).Nullable()
		table.String("status").Default("calculated")
		table.ForeignID("attendance_summary_id").Nullable().References("attendance_daily_summaries")
		table.TimestampTZ("locked_at").Nullable()
		table.TimestampsTZ()

		table.Index("employee_id", "work_date")
		table.Index("status")
	})
}
