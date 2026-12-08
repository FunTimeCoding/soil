package load

import (
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func PackagesThrough(
	directory string,
	tags []string,
	overlay map[string][]byte,
	patterns ...string,
) ([]*packages.Package, *token.FileSet, error) {
	o := option.New(directory, tags)
	o.Overlay = overlay
	o.Strict = true
	o.TestVariants = true

	return resolve.Load(o, patterns...)
}
