package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeaveTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "leave_types", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.String("code")
		table.String("name")
		table.Boolean("is_paid").Default(true)
		table.Boolean("requires_attachment").Default(false)
		table.Boolean("allows_half_day").Default(true)
		table.Boolean("counts_calendar_days").Default(false)
		table.Integer("max_consecutive_days").Nullable()
		table.String("gender_restriction").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("company_id", "code")
	})
}
