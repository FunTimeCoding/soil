package pruned_tree

import "io/fs"

func (t *Tree) ReadFile(name string) ([]byte, error) {
	if _, e := t.Stat(name); e != nil {
		return nil, e
	}

	return fs.ReadFile(t.base, name)
}
