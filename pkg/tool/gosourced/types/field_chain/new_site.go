package field_chain

import (
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func NewSite(
	owner *packages.Package,
	file *ast.File,
	read *ast.SelectorExpr,
	qualifiers map[string]string,
	label string,
) *Site {
	return &Site{
		Owner:      owner,
		File:       file,
		Read:       read,
		Qualifiers: qualifiers,
		Label:      label,
	}
}
