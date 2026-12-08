package warm_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"
	"maps"
	"path"
	"slices"
)

func (t *Tree) install(
	relative string,
	listed *tree_entry.Entry,
	observed *tree_entry.Entry,
	content []byte,
) bool {
	t.lock.Lock()
	defer t.lock.Unlock()

	if t.entries[relative] != listed {
		return false
	}

	if observed != nil && observed.Same(listed) {
		t.content[relative] = content

		return false
	}

	entries := maps.Clone(t.entries)

	if observed == nil {
		delete(entries, relative)
		delete(t.content, relative)
		parent := path.Dir(relative)
		children := maps.Clone(t.children)
		children[parent] = slices.DeleteFunc(
			slices.Clone(children[parent]),
			func(name string) bool {
				return name == path.Base(relative)
			},
		)
		t.children = children
	} else {
		entries[relative] = observed
		t.content[relative] = content
	}

	t.entries = entries

	return true
}
