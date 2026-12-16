package gofix

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func (r *run) remembered(
	directory string,
	patterns []string,
) ([]*packages.Package, *token.FileSet) {
	key := loadKey(directory, patterns)

	if loaded, set, _, okay := r.workspace.Remembered(key); okay {
		return loaded, set
	}

	o := option.New(directory, r.workspace.Tags(directory))
	o.Overlay = r.workspace.Overlay()
	o.Strict = true
	o.Source = load_source.New(o.Overlay)
	result, set, e := resolve.Load(o, patterns...)
	errors.PanicOnError(e)
	r.workspace.Remember(key, result, set, o.Source)

	return result, set
}
