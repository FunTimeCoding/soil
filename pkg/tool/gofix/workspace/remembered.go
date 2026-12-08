package workspace

import (
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func (w *Workspace) Remembered(key string) (
	[]*packages.Package,
	*token.FileSet,
	*load_source.Source,
	bool,
) {
	if w.loaded == nil ||
		w.loadedKey != key ||
		w.loadedWrites != w.layer.Writes() {
		return nil, nil, nil, false
	}

	return w.loaded, w.loadedSet, w.loadedSource, true
}
