package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkScheduleDaysTable(ctx context.Context) error {
	return schema.Create(ctx, "work_schedule_days", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.Date("work_date")
		table.Integer("sequence").Default(1)
		table.ForeignID("shift_id").Nullable().Constrained()
		table.ForeignID("assignment_id").Nullable().References("employee_shift_assignments")
		table.String("day_type").Default("work")
		table.Boolean("is_override").Default(false)
		table.TimestampsTZ()

		table.Unique("employee_id", "work_date", "sequence")
		table.Index("work_date")
	})
}
