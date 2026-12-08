package warm_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"
	"path"
)

func (t *Tree) Entry(p string) (*tree_entry.Entry, bool) {
	entries, _ := t.state()
	e, found := entries[path.Clean(p)]

	return e, found
}
