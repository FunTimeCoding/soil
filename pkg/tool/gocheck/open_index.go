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

	if graph == nil {
		graph = module_graph.Build(o.Trees, o.Root)
	}

	return index.NewWithGraph(
		o.Index,
		o.Root,
		graph,
		goanalyze.Kinds()...,
	)
}
