package restricted_literal

import (
	"github.com/funtimecoding/soil/pkg/lint/types/restriction"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func matches(
	p *packages.Package,
	named *types.Named,
	rule restriction.Restriction,
) bool {
	o := named.Obj()

	if o.Pkg() != nil && o.Pkg().Path() == rule.Package &&
		o.Name() == rule.Symbol {
		return true
	}

	if !rule.Underlying {
		return false
	}

	target := findNamed(
		p.Types,
		rule.Package,
		rule.Symbol,
		map[*types.Package]bool{},
	)

	return target != nil &&
		types.Identical(named.Underlying(), target.Underlying())
}
