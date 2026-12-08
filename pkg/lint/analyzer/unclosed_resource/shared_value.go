package unclosed_resource

import (
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func sharedValue(
	p *packages.Package,
	e ast.Expr,
) bool {
	return isPackageVariable(rootIdentifier(p, ast.Unparen(e)))
}
