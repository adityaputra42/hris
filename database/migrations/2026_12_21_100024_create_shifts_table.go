package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createShiftsTable(ctx context.Context) error {
	return schema.Create(ctx, "shifts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.String("code")
		table.String("name")
		table.Time("start_time").Nullable()
		table.Time("end_time").Nullable()
		table.Boolean("crosses_midnight").Default(false)
		table.Boolean("is_flexible").Default(false)
		table.Integer("required_minutes").Nullable()
		table.Integer("late_tolerance_minutes").Default(0)
		table.Integer("early_leave_tolerance_minutes").Default(0)
		table.Integer("clock_in_window_minutes").Default(120)
		table.String("color").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("company_id", "code")
	})
}
