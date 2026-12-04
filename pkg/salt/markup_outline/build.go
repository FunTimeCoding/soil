package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/outline"
)

func (b *Builder) Build(template *node.Node) *outline.Outline {
	b.walk(template.Body)
	b.endLine()

	return outline.New(entryTree(b.lines), b.tags)
}
