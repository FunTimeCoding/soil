package gofix

import (
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"go/token"
	"golang.org/x/tools/go/packages"
	"os"
)

func Load(
	directory string,
	patterns []string,
) ([]*packages.Package, *token.FileSet, error) {
	o := option.New(directory, build_tag.Discover(os.DirFS(directory)))
	o.Strict = true

	return resolve.Load(o, patterns...)
}
