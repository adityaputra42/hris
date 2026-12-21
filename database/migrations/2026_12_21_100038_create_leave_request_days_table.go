package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeaveRequestDaysTable(ctx context.Context) error {
	return schema.Create(ctx, "leave_request_days", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("leave_request_id").Constrained().CascadeOnDelete()
		table.ForeignID("employee_id").Constrained()
		table.Date("leave_date")
		table.String("session").Default("full")
		table.Decimal("day_fraction", 3, 2).Default(1)
		table.ForeignID("leave_balance_id").Nullable().Constrained()
		table.TimestampsTZ()

		table.Unique("leave_request_id", "leave_date")
		table.Index("employee_id", "leave_date")
	})
}
