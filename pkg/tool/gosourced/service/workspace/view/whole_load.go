package view

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/load"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func wholeLoad(
	directory string,
	snapshot *index.Snapshot,
	packagePaths ...string,
) ([]*packages.Package, *token.FileSet, error) {
	patterns := []string{goModConstant.AllPackages}
	var reachable []string

	for _, p := range packagePaths {
		if p == "" {
			continue
		}

		reachable = append(reachable, p)

		if snapshot.Reaches(p) {
			patterns = append(patterns, p)
		}
	}

	return load.Reached(
		directory,
		snapshot.Graph().Tags,
		load.ReachedPaths(snapshot.Graph(), reachable),
		patterns...,
	)
}
