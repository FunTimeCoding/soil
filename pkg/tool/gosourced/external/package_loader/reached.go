package package_loader

import (
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"go/token"
	"golang.org/x/tools/go/packages"
	"strings"
)

func Reached(
	directory string,
	tags []string,
	reached map[string]bool,
	patterns ...string,
) ([]*packages.Package, *token.FileSet, error) {
	all, set, e := resolve.Load(option.New(directory, tags), patterns...)

	if e != nil {
		return nil, nil, e
	}

	var result []*packages.Package

	for _, p := range all {
		if len(p.Errors) == 0 {
			result = append(result, p)

			continue
		}

		if reached[p.PkgPath] ||
			reached[strings.TrimSuffix(p.PkgPath, constant.TestClauseSuffix)] {
			return nil, nil, resolve.LoadFailure(p, p.Errors[0])
		}
	}

	return resolve.PreferTestVariants(result), set, nil
}
