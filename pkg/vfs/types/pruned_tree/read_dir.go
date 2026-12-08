package pruned_tree

import (
	"io/fs"
	"path"
)

func (t *Tree) ReadDir(name string) ([]fs.DirEntry, error) {
	if _, e := t.Stat(name); e != nil {
		return nil, e
	}

	entries, e := fs.ReadDir(t.base, name)

	if e != nil {
		return nil, e
	}

	var result []fs.DirEntry

	for _, entry := range entries {
		if entry.IsDir() && t.prune(path.Join(name, entry.Name())) {
			continue
		}

		result = append(result, entry)
	}

	return result, nil
}
