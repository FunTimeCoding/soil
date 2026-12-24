package view

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/load"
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
		return load.Reached(
			directory,
			v.Tags(directory),
			load.ReachedPaths(g, packagePaths),
			patterns...,
		)
	}

	if len(patterns) == 0 {
		return nil, token.NewFileSet(), nil
	}

	return load.Packages(directory, v.Tags(directory), nil, patterns...)
}
