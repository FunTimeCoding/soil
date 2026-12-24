package index

import "github.com/funtimecoding/soil/pkg/source/module_graph"

func WithGraph(graph *module_graph.Graph) Option {
	return func(s *Snapshot) {
		s.graph = graph
	}
}
