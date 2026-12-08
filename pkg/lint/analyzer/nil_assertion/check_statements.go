package nil_assertion

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func checkStatements(
	p *packages.Package,
	results *output.Results,
	list []ast.Stmt,
) {
	for i, s := range list {
		e, okay := s.(*ast.ExprStmt)

		if !okay {
			continue
		}

		call, okay := e.X.(*ast.CallExpr)

		if !okay || len(call.Args) != 2 ||
			assertFunction(p, call) != constant.AssertNotNil {
			continue
		}

		target := ast.Unparen(call.Args[1])

		if !dereferenceable(p.TypesInfo.TypeOf(target)) {
			continue
		}

		for _, later := range list[i+1:] {
			read := dereference(p, later, target)

			if read == nil {
				continue
			}

			results.AddConcern(
				concern.NewPosition(
					constant.NilAssertionKey,
					fmt.Sprintf(
						constant.ReadAfterCheckFormat,
						types.ExprString(call),
						p.Fset.Position(read.Pos()).Line,
						types.ExprString(read.(ast.Expr)),
					),
					p.Fset.Position(call.Pos()),
				),
			)

			break
		}
	}
}
