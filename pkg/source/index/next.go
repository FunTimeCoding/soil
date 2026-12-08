package index

import (
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"maps"
)

func Next(
	trees *warm_forest.Forest,
	previous *Snapshot,
	changed []string,
) *Snapshot {
	previous.lock.Lock()
	sums := maps.Clone(previous.sums)
	memo := maps.Clone(previous.memo)
	previous.lock.Unlock()

	for _, p := range changed {
		if !system.FileExists(p) {
			delete(sums, p)
		}
	}

	return &Snapshot{
		root: previous.root,
		graph: module_graph.Update(
			trees,
			previous.graph,
			previous.root,
			changed,
		),
		store: previous.store,
		kinds: previous.kinds,
		sums:  sums,
		memo:  memo,
		build: previous.build,
	}
}
