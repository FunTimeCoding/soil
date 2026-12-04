package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/markup_outline"
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (r *Reader) Read(template *node.Node) []*edge.Edge {
	o := markup_outline.New().Build(template)

	for _, t := range o.Tags {
		r.tag(t)
	}

	for _, e := range o.Entries {
		r.root(e)
	}

	return r.edges
}
