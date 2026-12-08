package module_graph_tester

import (
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
)

func (o *Tester) Changed(
	root string,
	edit func(),
) []string {
	o.t.Helper()
	f := warm_forest.New()
	trees := module_graph.Trees(f, root)
	generation := f.Generation(trees...)
	edit()
	f.Refresh()
	changes, _ := f.Changed(generation)

	return module_graph.Built(changes, trees...)
}
