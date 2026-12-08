package example

import (
	"github.com/funtimecoding/soil/pkg/errors"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/preposition_name"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"os"
)

func Report() {
	root, _, f := lint.Root("", system.WorkDirectory())
	errors.PanicOnError(f)
	o := option.New(root, build_tag.Discover(os.DirFS(root)))
	o.Strict = true
	all, _, e := resolve.Load(o, goModConstant.AllPackages)
	errors.PanicOnError(e)
	loaded := resolve.PreferTestVariants(all)
	faces := face.NewWithIndex(
		index.New(
			index.DefaultDirectory(system.Home()),
			warm_forest.New(),
			root,
			face.Kind(),
		),
		loaded,
	)
	results := output.NewResultsWithDirectory(root)

	for _, p := range loaded {
		preposition_name.Check(p, results, faces)
	}

	output.PrintResults(results.Entries, false)
}
