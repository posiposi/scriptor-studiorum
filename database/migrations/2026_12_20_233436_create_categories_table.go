package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		// 既定の utf8mb4_0900_ai_ci は「ハ」と「バ」も同じ名前とみなすため、大文字と小文字や濁点、ひらがなとカタカナを区別する照合順序にする
		table.String("name").Length(50).Collation("utf8mb4_ja_0900_as_cs_ks")
		table.Timestamps()

		table.Unique("user_id", "name")
	})
}
