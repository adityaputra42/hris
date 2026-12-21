package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createShiftBreaksTable(ctx context.Context) error {
	return schema.Create(ctx, "shift_breaks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shift_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Time("start_time").Nullable()
		table.Time("end_time").Nullable()
		table.Integer("duration_minutes")
		table.Boolean("is_paid").Default(false)
		table.Boolean("is_auto_deducted").Default(true)
		table.TimestampsTZ()

		table.Index("shift_id")
	})
}
