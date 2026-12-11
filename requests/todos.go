// Package requests holds the validated input shared by the web and API
// handlers, like Laravel's form requests.
package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type StoreTodo struct {
	Title string `json:"title"`
}

func (f *StoreTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
	)
}

// UpdateTodo is a partial update: fields the request leaves out keep their value.
type UpdateTodo struct {
	Title     validation.Sometimes[string] `json:"title"`
	Completed validation.Sometimes[bool]   `json:"completed"`
}

func (f *UpdateTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
	)
}
