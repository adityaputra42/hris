package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployeeEmergencyContactsTable(ctx context.Context) error {
	return schema.Create(ctx, "employee_emergency_contacts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.String("name")
		table.String("relationship")
		table.String("phone")
		table.Text("address").Nullable()
		table.Boolean("is_primary").Default(false)
		table.TimestampsTZ()

		table.Index("employee_id")
	})
}
