package layer_tree

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"path/filepath"
)

func Find(
	l *layer.Layer,
	path string,
) (*Tree, string, bool) {
	var best string

	for _, root := range l.Roots() {
		clean := filepath.Clean(root)

		if system.InsideDirectory(clean, path) && len(clean) > len(best) {
			best = clean
		}
	}

	if best == "" {
		return nil, "", false
	}

	relative, e := filepath.Rel(best, filepath.Clean(path))

	if e != nil {
		return nil, "", false
	}

	if relative == soil.CurrentDirectory {
		return New(l, best), soil.CurrentDirectory, true
	}

	return New(l, best), filepath.ToSlash(relative), true
}
