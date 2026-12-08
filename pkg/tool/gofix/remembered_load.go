package gofix

import (
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
	"golang.org/x/tools/go/packages"
)

func RememberedLoad(
	w *workspace.Workspace,
	directory string,
	patterns []string,
) ([]*packages.Package, *load_source.Source, bool) {
	loaded, _, source, okay := w.Remembered(loadKey(directory, patterns))

	return loaded, source, okay
}
