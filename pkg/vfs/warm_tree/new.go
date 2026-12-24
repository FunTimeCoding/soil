package warm_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"
	"path/filepath"
)

func New(
	root string,
	o ...Option,
) *Tree {
	result := &Tree{
		root:     filepath.Clean(root),
		entries:  make(map[string]*tree_entry.Entry),
		children: make(map[string][]string),
		content:  make(map[string][]byte),
	}
	result.Refresh()

	for _, p := range o {
		p(result)
	}

	return result
}
