package gofix

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func loadThrough(
	directory string,
	patterns []string,
	w *workspace.Workspace,
) ([]*packages.Package, *token.FileSet) {
	key := loadKey(directory, patterns)

	if loaded, set, _, okay := w.Remembered(key); okay {
		return loaded, set
	}

	o := option.New(directory, w.Tags(directory))
	o.Overlay = w.Overlay()
	o.Strict = true
	o.Source = load_source.New(o.Overlay)
	result, set, e := resolve.Load(o, patterns...)
	errors.PanicOnError(e)
	w.Remember(key, result, set, o.Source)

	return result, set
}
