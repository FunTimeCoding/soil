package outline_tag

import (
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

type Tag struct {
	Node   *node.Node
	Guards []*guard.Guard
}
