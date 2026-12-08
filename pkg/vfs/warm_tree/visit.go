package warm_tree

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"
	"path"
)

func (t *Tree) Visit(
	directory func(string, *tree_entry.Entry) bool,
	file func(string, *tree_entry.Entry),
) {
	entries, children := t.state()
	var visit func(string)
	visit = func(parent string) {
		for _, name := range children[parent] {
			relative := path.Join(parent, name)
			e := entries[relative]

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
