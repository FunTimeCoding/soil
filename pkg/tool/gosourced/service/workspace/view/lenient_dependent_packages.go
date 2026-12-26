package view

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"go/token"
	"golang.org/x/tools/go/packages"
	"strings"
)

func (v *View) LenientDependentPackages(
	directory string,
	packagePath string,
) ([]*packages.Package, []*packages.Package, *token.FileSet, error) {
	g := v.Snapshot(directory).Graph()
	paths := []string{packagePath}
	patterns, wide := dependentPatterns(g, paths, v.full)

	if len(patterns) == 0 {
		return nil, nil, token.NewFileSet(), nil
	}

	loaded, broken, set, e := package_loader.Lenient(
		directory,
		v.Tags(directory),
		patterns...)

	if e != nil || !wide {
		return loaded, broken, set, e
	}

	reached := package_loader.ReachedPaths(g, paths)
	var reachable []*packages.Package

	for _, p := range broken {
		if reached[p.PkgPath] ||
			reached[strings.TrimSuffix(p.PkgPath, constant.TestClauseSuffix)] {
			reachable = append(reachable, p)
		}
	}

	return loaded, reachable, set, nil
}
