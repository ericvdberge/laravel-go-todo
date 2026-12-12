package search

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// searchGetDto is the search page's query string. r.QueryInto is lenient: an
// unknown mode is dropped, so the field keeps its starting value.
type searchGetDto struct {
	Q      string `json:"q"`
	Mode   string `json:"mode"`
	Rerank bool   `json:"rerank"`
}

func (f *searchGetDto) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Q, rule.Max(255)),
		rule.Field(&f.Mode, rule.In(modeHybrid, modeSemantic, modeText)),
	)
}
