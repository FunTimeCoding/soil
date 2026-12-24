package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (b *Builder) walk(nodes []*node.Node) {
	for _, n := range nodes {
		switch n.Kind {
		case constant.NodeKindOutput:
			b.walk(n.Body)
		case constant.NodeKindText:
			b.text(n.Text, n.Line)
		case constant.NodeKindPrint:
			b.tag(n)
			b.append(constant.PrintPlaceholder, n.Line)
		case constant.NodeKindConditional:
			b.tag(n)
			b.branches(n)
		case constant.NodeKindLoop:
			b.tag(n)
			b.guardBody(
				constant.GuardKindLoop,
				n.Expression,
				nil,
				n.Line,
				n.Body,
			)
			b.guardBody(
				constant.GuardKindLoop,
				nil,
				[]*expression.Expression{n.Expression},
				n.Line,
				n.Otherwise,
			)
		case constant.NodeKindMacro:
			b.tag(n)
			b.guardBody(constant.GuardKindMacro, nil, nil, n.Line, n.Body)
		default:
			b.tag(n)
		}
	}
}
