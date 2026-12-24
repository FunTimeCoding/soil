package face

import (
	"github.com/funtimecoding/soil/pkg/lint/fact"
	"golang.org/x/tools/go/packages"
)

func New(
	loaded []*packages.Package,
	o ...Option,
) *Set {
	result := &Set{
		methodInterfaces: make(map[string][]*fact.Interface),
		known:            make(map[string]bool),
	}
	result.Add(universe())
	seen := make(map[string]bool)

	for _, p := range loaded {
		if p.Types != nil {
			result.collect(p.Types, seen)
		}
	}

	for _, p := range o {
		p(result)
	}

	return result
}
