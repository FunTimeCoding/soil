package view

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"go/token"
	"golang.org/x/tools/go/packages"
	"slices"
	"strings"
)

func (v *View) SubtreeLoad(
	directory string,
	packagePath string,
) ([]*packages.Package, *token.FileSet, error) {
	g := v.Snapshot(directory).Graph()
	reached := package_loader.ReachedPaths(
		g,
		[]string{join.Empty(packagePath, goModConstant.RecursivePattern)},
	)

	if v.full {
		return package_loader.Reached(
			directory,
			v.Tags(directory),
			reached,
			goModConstant.AllPackages,
		)
	}

	prefix := join.Empty(packagePath, "/")
	inside := func(p string) bool {
		return p == packagePath || strings.HasPrefix(p, prefix) ||
			p == join.Empty(packagePath, constant.TestClauseSuffix)
	}
	var patterns []string
	own := false

	for path, u := range g.Units {
		if inside(path) {
			own = true
			patterns = append(patterns, u.Directory)

			continue
		}

		if slices.ContainsFunc(u.Imports, inside) {
			patterns = append(patterns, u.Directory)
		}
	}

	if !own {
		return package_loader.Reached(
			directory,
			v.Tags(directory),
			reached,
			goModConstant.AllPackages,
		)
	}

	return package_loader.Packages(
		directory,
		v.Tags(directory),
		nil,
		patterns...)
}
