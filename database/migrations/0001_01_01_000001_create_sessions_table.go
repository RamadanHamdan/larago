package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createSessionsTable(ctx context.Context) error {
	if err := session.CreateTable(ctx); err != nil {
		return err
	}

	return schema.Alter(ctx, "sessions", func(table *schema.Blueprint) {
		table.UUID("user_id").Nullable().Change().Using("NULL::uuid")
	})
}
