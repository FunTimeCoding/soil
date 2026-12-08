package view

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/load"
	"go/token"
	"golang.org/x/tools/go/packages"
	"strings"
)

func (v *View) SubtreeLoad(
	directory string,
	packagePath string,
) ([]*packages.Package, *token.FileSet, error) {
	g := v.Snapshot(directory).Graph()
	reached := load.ReachedPaths(
		g,
		[]string{join.Empty(packagePath, goModConstant.RecursivePattern)},
	)

	if v.full {
		return load.Around(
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

		for _, i := range u.Imports {
			if inside(i) {
				patterns = append(patterns, u.Directory)

				break
			}
		}
	}

	if !own {
		return load.Around(
			directory,
			v.Tags(directory),
			reached,
			goModConstant.AllPackages,
		)
	}

	return load.Packages(directory, v.Tags(directory), patterns...)
}
