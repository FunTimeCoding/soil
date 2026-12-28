package view

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"golang.org/x/tools/go/packages"
)

func (v *View) UnreadDependents(
	directory string,
	packagePath string,
) ([]*packages.Package, error) {
	s := v.Snapshot(directory)
	i := s.References()
	reached := dependentPaths(s, []string{packagePath})
	var patterns []string

	for _, unit := range i.Unindexed() {
		if reached[unit] {
			patterns = append(patterns, i.Directory(unit))
		}
	}

	if len(patterns) == 0 {
		return nil, nil
	}

	_, broken, _, e := package_loader.Lenient(
		directory,
		v.Tags(directory),
		patterns...)

	return broken, e
}
