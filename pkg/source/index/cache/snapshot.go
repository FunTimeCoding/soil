package cache

import (
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/source/types/cache_entry"
	"slices"
)

func (c *Cache) Snapshot(root string) *index.Snapshot {
	c.lock.Lock()
	cached := c.entries[root]
	c.lock.Unlock()
	trees := module_graph.Trees(c.trees, root)
	var result *index.Snapshot
	var generation uint64

	if cached != nil && slices.Equal(cached.Trees, trees) {
		var changes map[string][]string
		changes, generation = c.trees.Changed(cached.Generation)
		changed := module_graph.Built(changes, trees...)

		if len(changed) == 0 {
			result = cached.Snapshot
		} else {
			result = index.Next(c.trees, cached.Snapshot, changed)
		}
	} else {
		generation = c.trees.Generation(trees...)
		result = index.NewWithGraph(
			c.directory,
			root,
			module_graph.Build(c.trees, root),
			c.kinds...,
		)
	}

	c.lock.Lock()
	c.entries[root] = cache_entry.New(trees, generation, result)
	c.lock.Unlock()

	return result
}
