package state_tree

import "path"

func (t *Tree) presentPaths() map[string]bool {
	result := map[string]bool{}

	for f := range t.files {
		for p := f; p != "." && p != "/" && !result[p]; p = path.Dir(p) {
			result[p] = true
		}
	}

	return result
}
