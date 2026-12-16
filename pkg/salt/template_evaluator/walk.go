package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) walk(
	nodes []*node.Node,
	reach constant.Truth,
) {
	for _, n := range nodes {
		switch n.Kind {
		case constant.NodeKindOutput:
			e.walk(n.Body, reach)
		case constant.NodeKindPrint:
			e.printFailure(e.expressions.Value(n.Expression), reach)
			e.mutation(n.Expression)
		case constant.NodeKindExpressionStatement:
			e.valueFailure(e.expressions.Value(n.Expression), reach)
			e.mutation(n.Expression)
		case constant.NodeKindAssignment:
			e.assignment(n, reach)
		case constant.NodeKindConditional:
			e.branchChain(n, reach)
		case constant.NodeKindLoop:
			e.loopBody(n, reach)
		case constant.NodeKindMacro, constant.NodeKindImport, constant.NodeKindSaltImport:
			e.expressions.Assign(
				n.Name,
				value.NewKind(constant.ValueKindUnknown),
			)
		case constant.NodeKindSelectiveImport:
			e.importedNames(n)
		}
	}
}
