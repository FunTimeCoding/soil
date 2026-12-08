package pruned_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_file"
	"io/fs"
)

func (t *Tree) Open(name string) (fs.File, error) {
	stat, e := t.Stat(name)

	if e != nil {
		return nil, e
	}

	if stat.IsDir() {
		entries, f := t.ReadDir(name)

		if f != nil {
			return nil, f
		}

		return tree_file.New(name, stat, nil, entries), nil
	}

	content, f := t.ReadFile(name)

	if f != nil {
		return nil, f
	}

	return tree_file.New(name, stat, content, nil), nil
}
