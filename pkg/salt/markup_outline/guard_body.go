package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (b *Builder) guardBody(
	kind constant.GuardKind,
	condition *expression.Expression,
	excluded []*expression.Expression,
	line int,
	body []*node.Node,
) {
	if len(body) == 0 {
		return
	}

	b.guards = append(b.guards, guard.New(kind, condition, excluded, line))
	b.walk(body)
	b.guards = b.guards[:len(b.guards)-1]
}
