package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBranchesTable(ctx context.Context) error {
	return schema.Create(ctx, "branches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.String("code")
		table.String("name")
		table.Text("address").Nullable()
		table.String("city").Nullable()
		table.String("province").Nullable()
		table.String("phone").Nullable()
		table.Decimal("latitude", 10, 7).Nullable()
		table.Decimal("longitude", 10, 7).Nullable()
		table.Integer("geofence_radius_m").Nullable()
		table.String("timezone").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("company_id", "code")
	})
}
