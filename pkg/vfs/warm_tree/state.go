package warm_tree

import "github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"

func (t *Tree) state() (map[string]*tree_entry.Entry, map[string][]string) {
	t.lock.Lock()
	defer t.lock.Unlock()

	return t.entries, t.children
}
