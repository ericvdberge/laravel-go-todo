package models

import (
	"time"

	"go.laravel.com/model"
)

type Todo struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Ordered lists open todos first, newest first.
func Ordered(q *model.Builder[Todo]) *model.Builder[Todo] {
	return q.OrderBy("completed").Latest("id")
}

func Completed(q *model.Builder[Todo]) *model.Builder[Todo] {
	return q.WhereEq("completed", true)
}
