package view

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func (v *View) DependentPackages(
	directory string,
	packagePaths ...string,
) ([]*packages.Package, *token.FileSet, error) {
	g := v.Snapshot(directory).Graph()
	patterns, wide := dependentPatterns(g, packagePaths, v.full)

	if wide {
		return package_loader.Reached(
			directory,
			v.Tags(directory),
			package_loader.ReachedPaths(g, packagePaths),
			patterns...,
		)
	}

	if len(patterns) == 0 {
		return nil, token.NewFileSet(), nil
	}

	return package_loader.Packages(
		directory,
		v.Tags(directory),
		nil,
		patterns...)
}
