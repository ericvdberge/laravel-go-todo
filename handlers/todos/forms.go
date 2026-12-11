package todos

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// StoreTodo is the input for creating a todo.
type StoreTodo struct {
	Title string `json:"title"`
}

func (f *StoreTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
	)
}

// UpdateTodo is the input for a partial update: only the fields sent change.
type UpdateTodo struct {
	Title     validation.Sometimes[string] `json:"title"`
	Completed validation.Sometimes[bool]   `json:"completed"`
}

func (f *UpdateTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
	)
}
