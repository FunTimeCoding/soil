package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) importedNames(n *node.Node) {
	for i, name := range n.Names {
		if i < len(n.Aliases) && n.Aliases[i] != "" {
			name = n.Aliases[i]
		}

		e.expressions.Assign(name, value.NewKind(constant.ValueKindUnknown))
	}
}
