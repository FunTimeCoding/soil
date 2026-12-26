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
		loaded:           make(map[string]bool, len(loaded)),
	}
	result.Add(universe())
	seen := make(map[string]bool)

	for _, p := range loaded {
		result.loaded[p.PkgPath] = true

		if p.Types != nil {
			result.collect(p.Types, seen)
		}
	}

	for _, p := range o {
		p(result)
	}

	return result
}
