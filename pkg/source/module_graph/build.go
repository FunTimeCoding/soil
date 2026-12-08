package module_graph

import (
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
)

func Build(
	f *warm_forest.Forest,
	root string,
) *Graph {
	t := f.Tree(root)
	module, requirements, replaced := readModule(f, root)

	for _, directory := range replaced {
		if system.DirectoryExists(directory) {
			f.Tree(directory)
		}
	}

	fileTags := rootedTags(t.Root(), build_tag.Files(t))
	c := forestContext(f)
	c.BuildTags = build_tag.Union(fileTags)
	nodes, units := treeNodes(&c, t, module)
	reachReplaced(&c, nodes, units, replaced)

	return NewGraph(nodes, units, fileTags, requirements)
}
