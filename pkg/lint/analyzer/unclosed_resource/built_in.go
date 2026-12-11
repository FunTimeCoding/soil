package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/types/resource_candidate"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func builtIn(
	p *packages.Package,
	body *ast.BlockStmt,
	l *ast.FuncLit,
	s *Summaries,
	e ast.Expr,
	seen map[*types.Var]bool,
) bool {
	if !s.obligates(p.TypesInfo.TypeOf(e)) || builtHere(e) {
		return true
	}

	switch v := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		return !s.isUnowned(p, l.Body, resource_candidate.Candidate{Call: v})
	case *ast.Ident:
		o, okay := p.TypesInfo.Uses[v].(*types.Var)

		if !okay || seen[o] || declaresWithValue(p, body, o) {
			return false
		}

		seen[o] = true
		values := assignedValues(p, body, o)

		if len(values) == 0 {
			return false
		}

		for _, a := range values {
			if a.Pos() < l.Body.Pos() || a.End() > l.Body.End() ||
				!builtIn(p, body, l, s, a, seen) {
				return false
			}
		}

		return true
	}

	return false
}
