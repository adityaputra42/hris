package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttendanceDevicesTable(ctx context.Context) error {
	return schema.Create(ctx, "attendance_devices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("branch_id").Nullable().Constrained()
		table.String("code")
		table.String("name")
		table.String("type")
		table.String("serial_number").Nullable()
		table.String("api_key_hash").Nullable()
		table.String("ip_address").Nullable()
		table.TimestampTZ("last_seen_at").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("company_id", "code")
	})
}
