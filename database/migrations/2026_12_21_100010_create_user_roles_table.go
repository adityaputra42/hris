package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained()
		table.ForeignID("company_id").Nullable().Constrained()
		table.ForeignID("branch_id").Nullable().Constrained()
		table.ForeignID("department_id").Nullable().Constrained()
		table.ForeignID("granted_by_user_id").Nullable().References("users")
		table.TimestampTZ("expires_at").Nullable()
		table.TimestampsTZ()

		table.Unique("user_id", "role_id")
		table.Index("role_id")
	})
}
