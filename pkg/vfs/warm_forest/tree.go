package warm_forest

import (
	"github.com/funtimecoding/soil/pkg/vfs/warm_tree"
	"path/filepath"
)

func (f *Forest) Tree(root string) *warm_tree.Tree {
	clean := filepath.Clean(root)
	f.lock.Lock()
	t, found := f.trees[clean]
	f.lock.Unlock()

	if found {
		return t
	}

	result := warm_tree.New(
		clean,
		warm_tree.WithObserver(
			func(relative string) {
				f.record(map[string][]string{clean: {relative}})
			},
		),
	)
	f.lock.Lock()
	defer f.lock.Unlock()

	if t, found := f.trees[clean]; found {
		return t
	}

	f.trees[clean] = result

	return result
}
