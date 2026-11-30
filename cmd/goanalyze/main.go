package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze/configuration"
	goanalyzeConstant "github.com/funtimecoding/soil/pkg/tool/goanalyze/constant"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze/option"
)

func main() {
	s := instrument.NewCommandLine(goanalyzeConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(goanalyzeConstant.Identity)
	a.Instrument(s)
	a.Boolean("summary", false, "One line per file")
	a.Boolean(
		"comment",
		false,
		"Include the stray_comment lint (default on where strata/tool/goanalyze.yaml sets comment: true)",
	)
	a.Boolean(
		"full",
		false,
		"Index by loading the whole module instead of the persisted per-package facts",
	)
	a.String(
		argumentConstant.Root,
		"",
		"Repository root to analyze, discovered upward from the working directory when empty",
	)
	a.Parse()
	t := terminal.New(s)
	build_tag.Memoize()
	root, work, e := lint.Root(
		a.GetString(argumentConstant.Root),
		system.WorkDirectory(),
	)

	if e != nil {
		t.Exitf("%s\n", e)
	}

	patterns, f := lint.Patterns(root, work, a.Positionals())

	if f != nil {
		t.Exitf("%s\n", f)
	}

	lint.Header(
		goanalyzeConstant.Identity.Name(),
		root,
		lint.PatternDetail(patterns),
	)
	o := option.New()
	o.Root = root
	o.Summary = a.GetBoolean("summary")
	o.Comment = a.GetBoolean("comment") || configuration.Load(root).Comment
	o.Full = a.GetBoolean("full")
	o.Patterns = patterns
	o.Index = index.DefaultDirectory(system.Home())
	found, g := goanalyze.Run(o)
	resolve.ExitOnLoadFailure(g)

	if found {
		t.Exit(1)
	}
}
