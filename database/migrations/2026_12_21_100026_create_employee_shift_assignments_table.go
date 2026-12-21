package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployeeShiftAssignmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "employee_shift_assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.ForeignID("shift_id").Constrained()
		table.Date("start_date")
		table.Date("end_date").Nullable()
		table.JSONB("days_of_week").Nullable()
		table.String("source").Default("manual")
		table.ForeignID("assigned_by_user_id").Nullable().References("users")
		table.Text("notes").Nullable()
		table.TimestampsTZ()

		table.Index("employee_id", "start_date")
		table.Index("shift_id")
	})
}
