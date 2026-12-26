package view

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"go/token"
	"golang.org/x/tools/go/packages"
	"slices"
	"strings"
)

func (v *View) ImportersLoad(
	directory string,
	packagePath string,
	subtree bool,
) ([]*packages.Package, *token.FileSet, error) {
	g := v.Snapshot(directory).Graph()
	reach := []string{packagePath}

	if subtree {
		reach = []string{
			join.Empty(packagePath, goModConstant.RecursivePattern),
		}
	}

	if v.full {
		return package_loader.Reached(
			directory,
			v.Tags(directory),
			package_loader.ReachedPaths(g, reach),
			goModConstant.AllPackages,
		)
	}

	prefix := join.Empty(packagePath, "/")
	inside := func(p string) bool {
		return p == packagePath || subtree && strings.HasPrefix(p, prefix)
	}
	units := g.Units
	var patterns []string

	for _, u := range units {
		if slices.ContainsFunc(u.Imports, inside) {
			patterns = append(patterns, u.Directory)
		}
	}

	if len(patterns) == 0 {
		return nil, token.NewFileSet(), nil
	}

	patterns = slices.Compact(slices.Sorted(slices.Values(patterns)))

	if 2*len(patterns) > len(units) {
		return package_loader.Reached(
			directory,
			v.Tags(directory),
			package_loader.ReachedPaths(g, reach),
			goModConstant.AllPackages,
		)
	}

	return package_loader.Packages(
		directory,
		v.Tags(directory),
		nil,
		patterns...)
}
