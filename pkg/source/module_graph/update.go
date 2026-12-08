package module_graph

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"maps"
	"path/filepath"
	"slices"
)

func Update(
	trees *warm_forest.Forest,
	previous *Graph,
	root string,
	changed []string,
) *Graph {
	for _, p := range changed {
		if name := filepath.Base(p); name == goModConstant.ModFile ||
			name == goModConstant.SumFile {
			return Build(trees, root)
		}
	}

	module, requirements, replaced := readModule(trees, root)
	fileTags := maps.Clone(previous.FileTags)

	for _, p := range changed {
		if !build_tag.Scanned(root, p) {
			continue
		}

		var content []byte

		if t, relative, found := trees.FindTree(p); found {
			if b, e := t.ReadFile(relative); e == nil {
				content = b
			}
		}

		if tags := build_tag.ExtractContent(content); len(tags) > 0 {
			fileTags[p] = tags
		} else {
			delete(fileTags, p)
		}
	}

	if !slices.Equal(build_tag.Union(fileTags), previous.Tags) {
		return Build(trees, root)
	}

	c := forestContext(trees)
	c.BuildTags = previous.Tags
	nodes := maps.Clone(previous.Nodes)
	units := maps.Clone(previous.Units)
	directories := make(map[string]bool)

	for _, p := range changed {
		directories[filepath.Dir(p)] = true
	}

	for directory := range directories {
		if p, inside := mainPath(root, module, directory); inside {
			delete(nodes, p)
			delete(units, p)
			delete(units, join.Empty(p, "_test"))
			n, directoryUnits := importDirectory(&c, directory, p)

			if n != nil {
				nodes[p] = n
			}

			for _, u := range directoryUnits {
				units[u.Path] = u
			}

			continue
		}

		if p, inside := replacedPath(replaced, directory); inside {
			delete(nodes, p)
		}
	}

	reach(&c, module, nodes, units, replaced)

	return NewGraph(nodes, units, fileTags, requirements)
}
