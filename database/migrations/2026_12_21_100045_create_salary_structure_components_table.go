package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSalaryStructureComponentsTable(ctx context.Context) error {
	return schema.Create(ctx, "salary_structure_components", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("structure_id").References("salary_structures").CascadeOnDelete()
		table.ForeignID("component_id").References("salary_components")
		table.Decimal("default_amount", 15, 2).Nullable()
		table.Decimal("percentage", 7, 4).Nullable()
		table.Text("formula").Nullable()
		table.Integer("sort_order").Default(0)
		table.TimestampsTZ()

		table.Unique("structure_id", "component_id")
	})
}
