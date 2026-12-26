package root_context

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/suppress"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
	"slices"
)

func checkSelector(
	p *packages.Package,
	results *output.Results,
	s *ast.SelectorExpr,
) {
	f, okay := p.TypesInfo.Uses[s.Sel].(*types.Func)

	if !okay || f.Pkg() == nil || f.Pkg().Path() != constant.ContextPackage {
		return
	}

	if !slices.Contains(constant.RootContextFunctions, f.Name()) {
		return
	}

	if suppress.IsSuppressed(p.Fset, p.Syntax, s, constant.RootContextKey) {
		return
	}

	results.AddConcern(
		concern.NewPosition(
			constant.RootContextKey,
			constant.RootContextMessage,
			p.Fset.Position(s.Pos()),
		),
	)
}
