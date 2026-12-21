package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/types/resource_candidate"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func builds(
	p *packages.Package,
	body *ast.BlockStmt,
	l *ast.FuncLit,
	s *Summaries,
	e ast.Expr,
	seen map[*types.Var]bool,
) bool {
	if builtHere(e) {
		return true
	}

	if _, produced := p.TypesInfo.TypeOf(e).(*types.Tuple); !produced &&
		!s.obligates(p.TypesInfo.TypeOf(e)) {
		return true
	}

	switch v := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		return !s.isUnowned(p, l.Body, resource_candidate.Candidate{Call: v})
	case *ast.Ident:
		o, okay := p.TypesInfo.Uses[v].(*types.Var)

		if !okay || seen[o] || initializes(p, body, o) {
			return false
		}

		seen[o] = true
		values, complete := assignedValues(p, body, o)

		if !complete || len(values) == 0 {
			return false
		}

		for _, a := range values {
			if a.Pos() < l.Body.Pos() || a.End() > l.Body.End() ||
				!builds(p, body, l, s, a, seen) {
				return false
			}
		}

		return true
	}

	return false
}
