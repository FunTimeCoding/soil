package gofix

import (
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func Load(
	directory string,
	patterns []string,
) ([]*packages.Package, *token.FileSet, error) {
	return resolve.LoadPackages(directory, patterns...)
}
