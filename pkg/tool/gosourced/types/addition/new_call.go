package addition

import (
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func NewCall(
	t *Target,
	owner *packages.Package,
	file *ast.File,
	call *ast.CallExpr,
	qualifiers map[string]string,
	argument string,
) *Call {
	return &Call{
		Argument:   argument,
		Target:     t,
		Owner:      owner,
		File:       file,
		Call:       call,
		Qualifiers: qualifiers,
	}
}
