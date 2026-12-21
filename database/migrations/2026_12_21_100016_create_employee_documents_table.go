package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployeeDocumentsTable(ctx context.Context) error {
	return schema.Create(ctx, "employee_documents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.String("document_type")
		table.String("title")
		table.String("file_path")
		table.String("original_name")
		table.String("mime_type").Nullable()
		table.Integer("file_size").Default(0)
		table.Date("issued_on").Nullable()
		table.Date("expires_on").Nullable()
		table.Boolean("is_confidential").Default(false)
		table.ForeignID("uploaded_by_user_id").Nullable().References("users")
		table.TimestampTZ("deleted_at").Nullable()
		table.TimestampsTZ()

		table.Index("employee_id", "document_type")
		table.Index("expires_on")
	})
}
