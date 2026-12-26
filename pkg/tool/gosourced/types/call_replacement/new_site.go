package call_replacement

import (
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func NewSite(
	owner *packages.Package,
	file *ast.File,
	call *ast.CallExpr,
	expression string,
	qualifiers map[string]string,
	label string,
) *Site {
	return &Site{
		Owner:      owner,
		File:       file,
		Call:       call,
		Expression: expression,
		Qualifiers: qualifiers,
		Label:      label,
	}
}
