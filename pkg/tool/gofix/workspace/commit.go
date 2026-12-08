package workspace

import (
	"github.com/funtimecoding/soil/pkg/source/concurrent_write"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
)

func (w *Workspace) Commit() ([]string, error) {
	if len(w.layer.Changes()) == 0 {
		return nil, nil
	}

	return w.layer.Commit(
		concurrent_write.Guard(
			w.layer.Roots(),
			func() []*module_graph.Graph {
				return module_graph.BuildEach(w.layer.Trees(), w.roots...)
			},
		),
	)
}
