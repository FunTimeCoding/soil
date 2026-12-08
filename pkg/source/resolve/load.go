package resolve

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/load_failure"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func Load(
	o *option.Load,
	patterns ...string,
) ([]*packages.Package, *token.FileSet, error) {
	set := o.FileSet

	if set == nil {
		set = token.NewFileSet()
	}

	result, e := packages.Load(
		&packages.Config{
			Mode:       o.Mode,
			Fset:       set,
			Dir:        o.Directory,
			Tests:      o.Tests,
			BuildFlags: TagFlags(o.Tags),
			Overlay:    o.Overlay,
			ParseFile:  recordingParse(o.Source),
		},
		patterns...,
	)

	if e != nil {
		return nil, nil, fmt.Errorf("load packages: %w", e)
	}

	if o.Strict {
		for _, p := range result {
			for _, f := range p.Errors {
				return nil, nil, load_failure.New(p.PkgPath, f)
			}
		}
	}

	if o.TestVariants {
		result = PreferTestVariants(result)
	}

	return result, set, nil
}
