package struct_literal

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/suppress"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func checkUnary(
	p *packages.Package,
	results *output.Results,
	expr *ast.UnaryExpr,
	module string,
	s *load_source.Source,
) {
	lit, okay := expr.X.(*ast.CompositeLit)

	if !okay {
		return
	}

	sel, okay := lit.Type.(*ast.SelectorExpr)

	if !okay {
		return
	}

	t := ownedType(p, sel, module, s)

	if t == nil {
		return
	}

	if suppress.IsSuppressed(p.Fset, p.Syntax, expr, "struct_literal") {
		return
	}

	results.AddConcern(
		concern.NewPosition(
			"struct_literal",
			fmt.Sprintf(
				"use a constructor function instead of &%s.%s{}",
				t.Pkg().Name(),
				t.Name(),
			),
			p.Fset.Position(expr.Pos()),
		),
	)
}
