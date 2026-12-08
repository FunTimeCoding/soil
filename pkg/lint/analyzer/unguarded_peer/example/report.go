package example

import (
	"github.com/funtimecoding/soil/pkg/errors"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/unguarded_peer"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/system"
	"os"
)

func Report() {
	root, _, f := lint.Root("", system.WorkDirectory())
	errors.PanicOnError(f)
	o := option.New(root, build_tag.Discover(os.DirFS(root)))
	o.Strict = true
	all, _, e := resolve.Load(o, goModConstant.AllPackages)
	errors.PanicOnError(e)
	results := output.NewResultsWithDirectory(root)

	for _, p := range resolve.PreferTestVariants(all) {
		unguarded_peer.Check(p, results)
	}

	output.PrintResults(results.Entries, false)
}
