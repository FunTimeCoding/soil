package nil_assertion

import (
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func dereference(
	p *packages.Package,
	s ast.Stmt,
	target ast.Expr,
) ast.Node {
	var result ast.Node
	ast.Inspect(
		s,
		func(n ast.Node) bool {
			if result != nil {
				return false
			}

			var base ast.Expr

			switch v := n.(type) {
			case *ast.SelectorExpr:
				base = v.X
			case *ast.IndexExpr:
				base = v.X
			case *ast.StarExpr:
				base = v.X
			default:
				return true
			}

			if same(p, ast.Unparen(base), target) {
				result = n
			}

			return result == nil
		},
	)

	return result
}
