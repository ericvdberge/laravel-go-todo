package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

var All = []db.Migration{
	{Name: "2026_12_11_000000_create_todos_table", Run: createTodosTable},
}

func createTodosTable(ctx context.Context) error {
	return schema.Create(ctx, "todos", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Boolean("completed").Default(false)
		table.Timestamps()
	})
}
