package example

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/forwarding_function"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"os"
)

func Report() {
	o := option.New(
		soil.CurrentDirectory,
		build_tag.Discover(os.DirFS(soil.CurrentDirectory)),
	)
	o.Strict = true
	all, _, e := resolve.Load(o, goModConstant.AllPackages)
	errors.PanicOnError(e)
	results := output.NewResultsWithDirectory(soil.CurrentDirectory)

	for _, p := range resolve.PreferTestVariants(all) {
		forwarding_function.Check(p, results)
	}

	output.PrintResults(results.Entries, false)
}
