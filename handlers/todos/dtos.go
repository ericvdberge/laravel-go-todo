package todos

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

const (
	filterAll       = "all"
	filterActive    = "active"
	filterCompleted = "completed"
)

// todoGetDto is the todo page's query string. r.QueryInto is lenient: an
// unknown filter is dropped, so the field keeps its starting value.
type todoGetDto struct {
	Filter string `json:"filter"`
}

func (f *todoGetDto) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Filter, rule.In(filterAll, filterActive, filterCompleted)),
	)
}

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
