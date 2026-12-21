package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOvertimeRatesTable(ctx context.Context) error {
	return schema.Create(ctx, "overtime_rates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.String("name")
		table.String("day_type")
		table.Decimal("hour_from", 5, 2)
		table.Decimal("hour_to", 5, 2).Nullable()
		table.Decimal("multiplier", 5, 2)
		table.Date("effective_from")
		table.Date("effective_to").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Index("company_id", "day_type", "effective_from")
	})
}
