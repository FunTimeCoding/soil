package load

import (
	"go/token"
	"golang.org/x/tools/go/packages"
)

func Packages(
	directory string,
	tags []string,
	patterns ...string,
) ([]*packages.Package, *token.FileSet, error) {
	return PackagesThrough(directory, tags, nil, patterns...)
}
