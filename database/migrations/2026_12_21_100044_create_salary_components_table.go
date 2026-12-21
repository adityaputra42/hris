package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSalaryComponentsTable(ctx context.Context) error {
	return schema.Create(ctx, "salary_components", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.String("code")
		table.String("name")
		table.String("type")
		table.String("category")
		table.String("calculation_type").Default("fixed")
		table.Boolean("is_taxable").Default(true)
		table.Boolean("affects_bpjs_base").Default(false)
		table.Boolean("is_recurring").Default(true)
		table.Boolean("is_system").Default(false)
		table.Text("default_formula").Nullable()
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("company_id", "code")
	})
}
