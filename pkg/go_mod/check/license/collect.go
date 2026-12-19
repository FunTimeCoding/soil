package license

import (
	"context"
	"github.com/funtimecoding/soil/pkg/go_mod"
	"github.com/funtimecoding/soil/pkg/go_mod/check/license/option"
	"github.com/funtimecoding/soil/pkg/go_mod/dependency"
)

func collect(x context.Context, o *option.License) []*dependency.Dependency {
	result := go_mod.ListDependencies(x, o.Path, o.Verbose)

	for _, r := range result {
		r.Validate()
	}

	return result
}
