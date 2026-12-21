package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttendanceSessionsTable(ctx context.Context) error {
	return schema.Create(ctx, "attendance_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.Date("work_date")
		table.Integer("sequence").Default(1)
		table.ForeignID("shift_id").Nullable().Constrained()
		table.ForeignID("clock_in_event_id").Nullable().References("attendance_events")
		table.ForeignID("clock_out_event_id").Nullable().References("attendance_events")
		table.TimestampTZ("clock_in_at")
		table.TimestampTZ("clock_out_at").Nullable()
		table.String("status").Default("open")
		table.Integer("open_slot").Nullable()
		table.Integer("worked_minutes").Default(0)
		table.Integer("break_minutes").Default(0)
		table.Integer("late_minutes").Default(0)
		table.Integer("early_leave_minutes").Default(0)
		table.Boolean("is_manual").Default(false)
		table.TimestampsTZ()

		table.Unique("employee_id", "work_date", "sequence")
		table.Unique("employee_id", "open_slot")
		table.Index("employee_id", "clock_in_at")
		table.Index("status")
	})
}
