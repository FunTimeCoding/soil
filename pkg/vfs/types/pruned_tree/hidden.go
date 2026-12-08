package pruned_tree

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"path"
)

func (t *Tree) hidden(
	name string,
	directory bool,
) bool {
	if name == soil.CurrentDirectory {
		return false
	}

	if directory && t.prune(name) {
		return true
	}

	for parent := path.Dir(name); parent != soil.CurrentDirectory; parent = path.Dir(parent) {
		if t.prune(parent) {
			return true
		}
	}

	return false
}
