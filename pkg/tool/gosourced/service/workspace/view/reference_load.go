package view

import (
	"github.com/funtimecoding/soil/pkg/source/index/xref"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
	"slices"
)

func (v *View) ReferenceLoad(
	directory string,
	packagePath string,
	targetPackagePath string,
	objects func(
		[]*packages.Package,
		*token.FileSet,
	) []types.Object,
) ([]*packages.Package, *token.FileSet, error) {
	snapshot := v.Snapshot(directory)

	if v.full {
		return wholeLoad(directory, snapshot, packagePath, targetPackagePath)
	}

	i := snapshot.References()
	reached := package_loader.ReachedPaths(
		snapshot.Graph(),
		[]string{packagePath, targetPackagePath},
	)

	if !i.Has(packagePath) && !snapshot.Reaches(packagePath) ||
		slices.ContainsFunc(
			i.Unindexed(),
			func(unit string) bool { return reached[unit] },
		) {
		return wholeLoad(directory, snapshot, packagePath, targetPackagePath)
	}

	patterns := []string{packagePath}

	if targetPackagePath != "" && i.Has(targetPackagePath) {
		patterns = append(patterns, targetPackagePath)
	}

	first, set, e := package_loader.Packages(
		directory,
		v.Tags(directory),
		nil,
		patterns...)

	if e != nil {
		return nil, nil, e
	}

	targets := objects(first, set)

	if len(targets) == 0 {
		return first, set, nil
	}

	loaded := len(patterns)

	for _, o := range targets {
		t, okay := xref.Target(o)

		if !okay {
			return wholeLoad(
				directory,
				snapshot,
				packagePath,
				targetPackagePath,
			)
		}

		for _, unit := range i.Referencing(t) {
			patterns = append(patterns, i.Directory(unit))
		}
	}

	if len(patterns) == loaded {
		return first, set, nil
	}

	patterns = slices.Compact(slices.Sorted(slices.Values(patterns)))

	if 2*len(patterns) > i.Count() {
		return wholeLoad(directory, snapshot, packagePath, targetPackagePath)
	}

	return package_loader.Packages(
		directory,
		v.Tags(directory),
		nil,
		patterns...)
}
