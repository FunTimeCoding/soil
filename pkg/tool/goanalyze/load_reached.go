package goanalyze

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"golang.org/x/tools/go/packages"
	"io"
)

func loadReached(
	directory string,
	tags []string,
	loaded []*packages.Package,
	notice io.Writer,
) []*packages.Package {
	paths := resolve.ReachedPackages(
		loaded,
		resolve.LocalReplacements(directory),
	)

	if len(paths) == 0 {
		return nil
	}

	result, _, e := resolve.Load(option.New(directory, tags), paths...)
	errors.PanicOnError(e)

	return resolve.PreferTestVariants(dropBroken(result, notice))
}
