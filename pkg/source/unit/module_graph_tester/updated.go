package module_graph_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
)

func (o *Tester) Updated(
	root string,
	edit func(),
) *module_graph.Graph {
	o.t.Helper()
	f := warm_forest.New()
	previous := module_graph.Build(f, root)
	trees := module_graph.Trees(f, root)
	generation := f.Generation(trees...)
	edit()
	f.Refresh()
	changes, _ := f.Changed(generation)
	updated := module_graph.Update(
		f,
		previous,
		root,
		module_graph.Built(changes, trees...),
	)
	assert.Any(o.t, module_graph.Build(warm_forest.New(), root), updated)

	return updated
}
