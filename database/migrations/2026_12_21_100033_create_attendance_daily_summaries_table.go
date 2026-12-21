package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttendanceDailySummariesTable(ctx context.Context) error {
	return schema.Create(ctx, "attendance_daily_summaries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.Date("work_date")
		table.ForeignID("shift_id").Nullable().Constrained()
		table.String("status")
		table.Integer("scheduled_minutes").Default(0)
		table.Integer("worked_minutes").Default(0)
		table.Integer("break_minutes").Default(0)
		table.Integer("late_minutes").Default(0)
		table.Integer("early_leave_minutes").Default(0)
		table.Integer("overtime_minutes").Default(0)
		table.Boolean("has_anomaly").Default(false)
		table.JSONB("anomaly_flags").Nullable()
		table.Integer("version").Default(1)
		table.TimestampTZ("computed_at")
		table.TimestampsTZ()

		table.Unique("employee_id", "work_date")
		table.Index("work_date", "status")
	})
}
