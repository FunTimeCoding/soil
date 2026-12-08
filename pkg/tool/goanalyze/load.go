package goanalyze

import (
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"golang.org/x/tools/go/packages"
)

func load(
	directory string,
	tags []string,
	reportedPatterns []string,
	loadedPatterns []string,
	source *load_source.Source,
) ([]*packages.Package, map[string]bool, error) {
	reported, e := resolve.ListPackages(directory, tags, reportedPatterns...)

	if e != nil {
		return nil, nil, e
	}

	o := option.New(directory, tags)
	o.Strict = true
	o.Source = source
	result, _, f := resolve.Load(o, loadedPatterns...)

	if f != nil {
		return nil, nil, f
	}

	return result, reported, nil
}
