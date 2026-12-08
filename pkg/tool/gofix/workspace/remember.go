package workspace

import (
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func (w *Workspace) Remember(
	key string,
	loaded []*packages.Package,
	set *token.FileSet,
	source *load_source.Source,
) {
	w.loadedKey = key
	w.loadedWrites = w.layer.Writes()
	w.loaded = loaded
	w.loadedSet = set
	w.loadedSource = source
}
