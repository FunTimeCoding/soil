package warm_tree

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/source/types/tree_entry"
	"path"
)

func (t *Tree) Visit(
	directory func(string, *tree_entry.Entry) bool,
	file func(string, *tree_entry.Entry),
) {
	var visit func(string)
	visit = func(parent string) {
		for _, name := range t.children[parent] {
			relative := path.Join(parent, name)
			e := t.entries[relative]

			if !e.Directory {
				file(relative, e)

				continue
			}

			if directory(relative, e) {
				visit(relative)
			}
		}
	}
	visit(soil.CurrentDirectory)
}
