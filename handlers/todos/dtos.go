package todos

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type todoPostDto struct {
	Title string `json:"title"`
}

func (f *todoPostDto) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
	)
}

// todoPatchDto is a partial update: fields the request leaves out keep their value.
type todoPatchDto struct {
	Title     validation.Sometimes[string] `json:"title"`
	Completed validation.Sometimes[bool]   `json:"completed"`
}

func (f *todoPatchDto) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
	)
}
