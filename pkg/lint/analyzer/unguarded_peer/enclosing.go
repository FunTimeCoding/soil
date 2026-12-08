package unguarded_peer

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
	"slices"
)

func enclosing(
	p *packages.Package,
	stack []ast.Node,
) types.Object {
	for _, s := range slices.Backward(stack) {
		if f, okay := s.(*ast.FuncDecl); okay {
			return p.TypesInfo.Defs[f.Name]
		}
	}

	return nil
}
