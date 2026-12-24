package field_chain

import (
	"go/ast"
	"golang.org/x/tools/go/packages"
)

type Site struct {
	Owner      *packages.Package
	File       *ast.File
	Read       *ast.SelectorExpr
	Qualifiers map[string]string
	Label      string
}
