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
) (bool, []string) {
	s, okay := t.Type().Underlying().(*types.Struct)

	if !okay {
		return false, nil
	}

	var held []string

	for f := range s.Fields() {
		for _, h := range []types.Type{f.Type(), elementType(f.Type())} {
			if !carriesObligation(h) {
				continue
			}

			k, named := heldType(h)

			if !named {
				return false, nil
			}

			held = append(held, k)
		}
	}

	for _, m := range methods {
		if startsGoroutine(m.Body) {
			return false, nil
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

	return result, held
}
