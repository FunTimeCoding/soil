package view

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"golang.org/x/tools/go/packages"
	"strings"
)

func (v *View) RegionPackages(
	directory string,
	region string,
) ([]*packages.Package, error) {
	if v.full {
		all, _, e := package_loader.Packages(
			directory,
			v.Tags(directory),
			nil,
			goModConstant.AllPackages,
		)

		return all, e
	}

	var patterns []string

	for path, u := range v.Snapshot(directory).Graph().Units {
		if strings.HasPrefix(path, region) {
			patterns = append(patterns, u.Directory)
		}
	}

	if len(patterns) == 0 {
		return nil, nil
	}

	all, _, e := package_loader.Packages(
		directory,
		v.Tags(directory),
		nil,
		patterns...)

	return all, e
}
