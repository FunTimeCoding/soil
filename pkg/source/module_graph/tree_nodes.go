package module_graph

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/source/types/tree_entry"
	"github.com/funtimecoding/soil/pkg/source/warm_tree"
	"go/build"
	"path"
	"path/filepath"
)

func treeNodes(
	c *build.Context,
	t *warm_tree.Tree,
	module string,
) (map[string]*Node, map[string]*Node) {
	result := make(map[string]*Node)
	units := make(map[string]*Node)
	add := func(relative string) {
		p := module

		if relative != soil.CurrentDirectory {
			p = path.Join(module, relative)
		}

		n, directoryUnits := importDirectory(
			c,
			filepath.Join(t.Root(), filepath.FromSlash(relative)),
			p,
		)

		if n != nil {
			result[p] = n
		}

		for _, u := range directoryUnits {
			units[u.Path] = u
		}
	}
	add(soil.CurrentDirectory)
	t.Visit(
		func(
			relative string,
			_ *tree_entry.Entry,
		) bool {
			if source.IsExcludedDirectory(path.Base(relative)) ||
				t.IsFile(path.Join(relative, goModConstant.ModFile)) {
				return false
			}

			add(relative)

			return true
		},
		func(
			string,
			*tree_entry.Entry,
		) {
		},
	)

	return result, units
}
