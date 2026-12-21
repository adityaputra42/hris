package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCompaniesTable(ctx context.Context) error {
	return schema.Create(ctx, "companies", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("legal_name")
		table.String("name")
		table.String("tax_number").Nullable()
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.Text("address").Nullable()
		table.String("timezone").Default("Asia/Jakarta")
		table.String("currency").Default("IDR")
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()
	})
}
