package models

import (
	"time"

	"go.laravel.com/model"
)

// EmbeddingDimensions is the size of the vectors in todos.embedding: what the
// embedding model (EMBEDDING_MODEL, sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2 by default) returns.
const EmbeddingDimensions = 384

// Todo is searchable by its title: as text (a case-insensitive substring
// match), and by meaning through the embedding Laravel stores in the table's
// embedding column whenever the title changes.
type Todo struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title" search:"text"`
	Completed bool      `json:"completed" db:",default" search:"filterable"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Todo) SearchEmbeddingDimensions() int {
	return EmbeddingDimensions
}

// Ordered lists open todos first, newest first.
func Ordered(q *model.Builder[Todo]) *model.Builder[Todo] {
	return q.OrderBy("completed").Latest("id")
}

func Completed(q *model.Builder[Todo]) *model.Builder[Todo] {
	return q.WhereEq("completed", true)
}
