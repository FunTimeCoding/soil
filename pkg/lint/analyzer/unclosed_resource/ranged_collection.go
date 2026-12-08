package unclosed_resource

import (
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func rangedCollection(
	p *packages.Package,
	x ast.Expr,
) ast.Expr {
	c, okay := ast.Unparen(x).(*ast.CallExpr)

	if !okay || len(c.Args) != 1 {
		return x
	}

	f := callee(p, c)

	if f == nil || f.Pkg() == nil {
		return x
	}

	switch f.Pkg().Path() {
	case "slices":
		if f.Name() == "Backward" || f.Name() == "Values" {
			return c.Args[0]
		}
	case "maps":
		if f.Name() == "Values" {
			return c.Args[0]
		}
	}

	return x
}
