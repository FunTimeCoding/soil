package call_replacement

import (
	"go/ast"
	"golang.org/x/tools/go/packages"
)

type Site struct {
	Owner      *packages.Package
	File       *ast.File
	Call       *ast.CallExpr
	Expression string
	Qualifiers map[string]string
	Label      string
}
