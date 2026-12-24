package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"slices"
)

func (b *Builder) branches(n *node.Node) {
	var earlier []*expression.Expression

	for _, branch := range append([]*node.Node{n}, n.Alternatives...) {
		b.guardBody(
			constant.GuardKindBranch,
			branch.Condition,
			slices.Clone(earlier),
			branch.Line,
			branch.Body,
		)
		earlier = append(earlier, branch.Condition)
	}

	if len(n.Otherwise) > 0 {
		b.guardBody(constant.GuardKindBranch, nil, earlier, n.Line, n.Otherwise)
	}
}
