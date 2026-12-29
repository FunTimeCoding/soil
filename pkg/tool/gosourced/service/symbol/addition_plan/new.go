package addition_plan

import (
	"go/token"
	"golang.org/x/tools/go/packages"
)

func New(
	all []*packages.Package,
	set *token.FileSet,
) *Plan {
	return &Plan{All: all, Set: set}
}
