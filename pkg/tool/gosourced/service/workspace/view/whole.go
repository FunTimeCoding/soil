package view

import (
	"go/token"
	"golang.org/x/tools/go/packages"
)

func (v *View) Whole(
	directory string,
	packagePaths ...string,
) ([]*packages.Package, *token.FileSet, error) {
	return wholeLoad(directory, v.Snapshot(directory), packagePaths...)
}
