package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttendanceEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "attendance_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.ForeignID("device_id").Nullable().References("attendance_devices")
		table.String("event_type")
		table.TimestampTZ("event_at")
		table.String("source").Default("web")
		table.String("idempotency_key").Nullable()
		table.Decimal("latitude", 10, 7).Nullable()
		table.Decimal("longitude", 10, 7).Nullable()
		table.Integer("accuracy_m").Nullable()
		table.String("ip_address").Nullable()
		table.ForeignID("recorded_by_user_id").Nullable().References("users")
		table.ForeignID("correction_id").Nullable().References("attendance_corrections")
		table.Text("notes").Nullable()
		table.TimestampsTZ()

		table.Unique("employee_id", "idempotency_key")
		table.Index("employee_id", "event_at")
		table.Index("event_at")
	})
}
