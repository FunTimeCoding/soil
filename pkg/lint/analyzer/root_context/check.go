package root_context

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/code_scope"
	"github.com/funtimecoding/soil/pkg/lint/constant"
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

		switch code_scope.File(p, p.Fset.Position(file.Pos()).Filename) {
		case constant.ScopeTest, constant.ScopeSupport:
			continue
		}

		ast.Inspect(
			file,
			func(n ast.Node) bool {
				s, okay := n.(*ast.SelectorExpr)

				if !okay {
					return true
				}

				checkSelector(p, results, s)

				return true
			},
		)
	}
}
