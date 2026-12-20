package symbol

import "go/ast"

func enclosingDeclaration(path []ast.Node) *ast.FuncDecl {
	for _, n := range path {
		if d, okay := n.(*ast.FuncDecl); okay {
			return d
		}
	}

	return nil
}
