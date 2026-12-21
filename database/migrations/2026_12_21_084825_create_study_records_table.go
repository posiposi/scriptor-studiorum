package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStudyRecordsTable(ctx context.Context) error {
	return schema.Create(ctx, "study_records", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		// 利用者を削除するとカテゴリの連動削除がこの制限で拒否されるため、利用者より先に学習記録を削除する必要がある
		table.ForeignUUID("category_id").Constrained().RestrictOnDelete()
		table.String("name").Length(100)
		table.Date("studied_on")
		table.SmallInteger("duration_minutes").Unsigned()
		table.String("memo").Length(2000).Nullable()
		table.Timestamps()

		table.Index("user_id", "studied_on")
	})
}
