package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeavePoliciesTable(ctx context.Context) error {
	return schema.Create(ctx, "leave_policies", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("leave_type_id").Constrained()
		table.ForeignID("employment_type_id").Nullable().Constrained()
		table.String("name")
		table.Decimal("entitlement_days", 6, 2).Default(0)
		table.String("accrual_method").Default("upfront")
		table.Decimal("accrual_amount", 6, 2).Nullable()
		table.Integer("min_service_months").Default(0)
		table.Decimal("carry_over_max_days", 6, 2).Nullable()
		table.Integer("carry_over_expiry_months").Nullable()
		table.Boolean("allow_negative_balance").Default(false)
		table.Date("effective_from")
		table.Date("effective_to").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Index("leave_type_id", "effective_from")
	})
}
