package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/models"
)

var All = []db.Migration{
	{Name: "2026_12_11_000000_create_todos_table", Run: createTodosTable},
	{Name: "2026_12_12_000000_add_embedding_to_todos_table", Run: addEmbeddingToTodosTable},
}

func createTodosTable(ctx context.Context) error {
	return schema.Create(ctx, "todos", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Boolean("completed").Default(false)
		table.Timestamps()
	})
}

// addEmbeddingToTodosTable adds the column that semantic search compares: on
// PostgreSQL a pgvector column (installing the extension) with an HNSW cosine
// index. SQLite has no vectors, so there the column is text: saving a todo's
// embedding still works, and only semantic search itself is unavailable.
func addEmbeddingToTodosTable(ctx context.Context) error {
	if db.From(ctx).Dialect() != db.Postgres {
		return schema.Alter(ctx, "todos", func(table *schema.Blueprint) {
			table.Text("embedding").Nullable()
		})
	}

	if err := schema.EnsureVectorExtension(ctx); err != nil {
		return err
	}

	return schema.Alter(ctx, "todos", func(table *schema.Blueprint) {
		table.Vector("embedding", models.EmbeddingDimensions).Nullable().Index()
	})
}
