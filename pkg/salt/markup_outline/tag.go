package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_tag"
	"slices"
)

func (b *Builder) tag(n *node.Node) {
	b.tags = append(b.tags, outline_tag.New(n, slices.Clone(b.guards)))
}
