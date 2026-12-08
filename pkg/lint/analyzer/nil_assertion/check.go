package nil_assertion

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func Check(
	p *packages.Package,
	results *output.Results,
) {
	for _, file := range p.Syntax {
		if ast.IsGenerated(file) {
			continue
		}

		ast.Inspect(
			file,
			func(n ast.Node) bool {
				switch v := n.(type) {
				case *ast.CallExpr:
					checkCall(p, results, v)
				case *ast.BlockStmt:
					checkStatements(p, results, v.List)
				case *ast.CaseClause:
					checkStatements(p, results, v.Body)
				case *ast.CommClause:
					checkStatements(p, results, v.Body)
				}

				return true
			},
		)
	}
}
