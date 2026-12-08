package load_source

import (
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func New(
	overlay map[string][]byte,
	loaded ...*packages.Package,
) *Source {
	result := &Source{
		overlay: overlay,
		parsed:  make(map[string][]byte),
		syntax:  make(map[string]*ast.File),
	}

	for _, p := range loaded {
		for _, f := range p.Syntax {
			result.syntax[p.Fset.File(f.Pos()).Name()] = f
		}
	}

	return result
}
