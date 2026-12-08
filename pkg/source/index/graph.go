package index

import "github.com/funtimecoding/soil/pkg/source/module_graph"

func (s *Snapshot) Graph() *module_graph.Graph {
	return s.graph
}
