package gofix

import (
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func buildGeneratedSet(p *packages.Package) map[string]bool {
	result := make(map[string]bool)

	for _, file := range p.Syntax {
		if ast.IsGenerated(file) {
			result[p.Fset.File(file.Pos()).Name()] = true
		}
	}

	return result
}
