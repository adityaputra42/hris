package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPayrollItemDetailsTable(ctx context.Context) error {
	return schema.Create(ctx, "payroll_item_details", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("payroll_item_id").Constrained().CascadeOnDelete()
		table.ForeignID("salary_component_id").Nullable().Constrained()
		table.String("component_code")
		table.String("component_name")
		table.String("type")
		table.String("category")
		table.Decimal("amount", 15, 2)
		table.Decimal("quantity", 10, 2).Nullable()
		table.Decimal("rate", 15, 4).Nullable()
		table.JSONB("basis").Nullable()
		table.Integer("sort_order").Default(0)
		table.TimestampsTZ()

		table.Index("payroll_item_id")
	})
}
