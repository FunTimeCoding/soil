package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func inert(
	p *packages.Package,
	t *types.TypeName,
	methods map[string]*ast.FuncDecl,
) bool {
	s, okay := t.Type().Underlying().(*types.Struct)

	if !okay {
		return false
	}

	for f := range s.Fields() {
		if carriesObligation(f.Type()) ||
			carriesObligation(elementType(f.Type())) {
			return false
		}
	}

	for _, m := range methods {
		if startsGoroutine(m.Body) {
			return false
		}
	}

	c := methods[constant.CloseMethod]
	r := receiver(p, c)
	result := true
	ast.Inspect(
		c.Body,
		func(n ast.Node) bool {
			if !result {
				return false
			}

			switch v := n.(type) {
			case *ast.CallExpr:
				result = lockCall(p, v, r) || pureBuiltin(p, v)
			case *ast.AssignStmt:
				for _, l := range v.Lhs {
					result = result && r != nil && rootIdentifier(p, l) == r
				}
			case *ast.IncDecStmt:
				result = r != nil && rootIdentifier(p, v.X) == r
			}

			return result
		},
	)

	return result
}
