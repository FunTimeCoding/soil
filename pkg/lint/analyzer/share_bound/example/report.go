package example

import (
	"github.com/funtimecoding/soil/pkg/errors"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/share_bound"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/system"
)

func Report() {
	root, _, f := lint.Root("", system.WorkDirectory())
	errors.PanicOnError(f)
	all, _, e := resolve.LoadPackages(root, goModConstant.AllPackages)
	errors.PanicOnError(e)
	results := output.NewResultsWithDirectory(root)

	for _, p := range resolve.PreferTestVariants(all) {
		share_bound.Check(p, results)
	}

	output.PrintResults(results.Entries, false)
}
