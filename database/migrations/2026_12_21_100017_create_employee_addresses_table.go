package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployeeAddressesTable(ctx context.Context) error {
	return schema.Create(ctx, "employee_addresses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.String("type")
		table.Text("street")
		table.String("village").Nullable()
		table.String("district").Nullable()
		table.String("city")
		table.String("province")
		table.String("postal_code").Nullable()
		table.String("country").Default("ID")
		table.Boolean("is_primary").Default(false)
		table.TimestampsTZ()

		table.Unique("employee_id", "type")
	})
}
