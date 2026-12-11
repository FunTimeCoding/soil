package unclosed_resource

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func checkFactory(
	p *packages.Package,
	results *output.Results,
	body *ast.BlockStmt,
	s *Summaries,
	field *types.Var,
	value ast.Expr,
) {
	if field == nil {
		return
	}

	l, okay := ast.Unparen(value).(*ast.FuncLit)

	if !okay {
		return
	}

	signature, okay := field.Type().Underlying().(*types.Signature)

	if !okay || signature.Results().Len() == 0 ||
		!s.obligates(signature.Results().At(0).Type()) {
		return
	}

	ast.Inspect(
		l.Body,
		func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				if len(v.Results) == 0 ||
					builtIn(p, body, l, s, v.Results[0], map[*types.Var]bool{}) {
					return true
				}

				results.AddConcern(
					concern.NewPosition(
						"unclosed_resource",
						fmt.Sprintf(
							"factory %s returns %s, which it did not build; whoever calls a factory owns what it returns, so build it here",
							field.Name(),
							types.ExprString(v.Results[0]),
						),
						p.Fset.Position(v.Results[0].Pos()),
					),
				)
			}

			return true
		},
	)
}
