package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPositionsTable(ctx context.Context) error {
	return schema.Create(ctx, "positions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("department_id").Nullable().Constrained()
		table.String("code")
		table.String("name")
		table.Integer("level").Default(1)
		table.Text("description").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("company_id", "code")
	})
}
