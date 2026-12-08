package workspace

import (
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"go/token"
	"golang.org/x/tools/go/packages"
)

type Workspace struct {
	diff         bool
	stacked      bool
	roots        []string
	layer        *layer.Layer
	allowed      func(string) bool
	loadedKey    string
	loadedWrites int
	loaded       []*packages.Package
	loadedSet    *token.FileSet
	loadedSource *load_source.Source
	tags         map[string][]string
}
