package gocheck

import (
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
)

func openIndex(
	o *option.Check,
	graph *module_graph.Graph,
) *index.Snapshot {
	if o.Snapshot != nil {
		return o.Snapshot(o.Root)
	}

	options := []index.Option{index.WithKinds(goanalyze.Kinds()...)}

	if graph != nil {
		options = append(options, index.WithGraph(graph))
	}

	return index.New(o.Index, o.Trees, o.Root, options...)
}
