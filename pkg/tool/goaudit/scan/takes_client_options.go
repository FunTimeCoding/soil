package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"go/ast"
)

func takesClientOptions(parameters []*ast.Field) bool {
	if len(parameters) == 0 {
		return false
	}

	e, okay := parameters[len(parameters)-1].Type.(*ast.Ellipsis)

	if !okay {
		return false
	}

	s, okay := e.Elt.(*ast.SelectorExpr)

	if !okay {
		return false
	}

	x, okay := s.X.(*ast.Ident)

	return okay && x.Name == constant.ClientOptionPackage &&
		s.Sel.Name == constant.ClientOptionType
}
