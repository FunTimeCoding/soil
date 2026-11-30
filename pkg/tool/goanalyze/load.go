package goanalyze

import (
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"golang.org/x/tools/go/packages"
)

func load(
	directory string,
	reportedPatterns []string,
	loadedPatterns []string,
) ([]*packages.Package, map[string]bool, error) {
	reported, e := resolve.ListPackages(directory, reportedPatterns...)

	if e != nil {
		return nil, nil, e
	}

	result, _, f := resolve.LoadPackages(directory, loadedPatterns...)

	if f != nil {
		return nil, nil, f
	}

	return result, reported, nil
}
