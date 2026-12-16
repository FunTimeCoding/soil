package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/types/resource_candidate"
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func isBorrowed(
	p *packages.Package,
	body *ast.BlockStmt,
	c resource_candidate.Candidate,
	s *Summaries,
) bool {
	selector, okay := c.Call.Fun.(*ast.SelectorExpr)

	if !okay {
		return false
	}

	if f := callee(p, c.Call); f != nil && f.Signature().Recv() != nil &&
		!isInterfaceMethod(f) {
		if s.isSelfReturning(f) {
			return s.chainBorrowed(p, body, selector.X)
		}

		return s.isLending(f)
	}

	receiver := rootIdentifier(p, selector.X)

	if receiver == nil {
		return false
	}

	return !defines(p, body, receiver) ||
		escapes(p, body, receiver, isRooted) ||
		passed(p, body, receiver, isRooted, s)
}
