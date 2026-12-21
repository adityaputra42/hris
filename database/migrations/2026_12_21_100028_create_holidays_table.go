package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHolidaysTable(ctx context.Context) error {
	return schema.Create(ctx, "holidays", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("branch_id").Nullable().Constrained()
		table.Date("holiday_date")
		table.String("name")
		table.String("type").Default("national")
		table.Boolean("is_paid").Default(true)
		table.Boolean("is_recurring").Default(false)
		table.TimestampsTZ()

		table.Unique("company_id", "holiday_date", "name")
		table.Index("holiday_date")
	})
}
