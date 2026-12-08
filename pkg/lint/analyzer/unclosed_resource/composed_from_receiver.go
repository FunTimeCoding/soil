package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func composedFromReceiver(
	p *packages.Package,
	body *ast.BlockStmt,
	c *ast.CompositeLit,
	indices map[*types.Var]int,
	visited map[*types.Var]bool,
	via *[]string,
) bool {
	receiver := make(map[*types.Var]int)

	for v, i := range indices {
		if i == constant.ReceiverArgument {
			receiver[v] = i
		}
	}

	if len(receiver) == 0 {
		return false
	}

	found := false

	for _, element := range c.Elts {
		if pair, okay := element.(*ast.KeyValueExpr); okay {
			element = pair.Value
		}

		if !mayCarry(p.TypesInfo.TypeOf(element)) ||
			isZeroValue(p, body, element) {
			continue
		}

		if !lentFrom(p, body, element, receiver, visited, via) {
			return false
		}

		found = true
	}

	return found
}
