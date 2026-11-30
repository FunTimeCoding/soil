package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gofix"
	gofixConstant "github.com/funtimecoding/soil/pkg/tool/gofix/constant"
	"github.com/funtimecoding/soil/pkg/tool/gofix/option"
)

func main() {
	s := instrument.NewCommandLine(gofixConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gofixConstant.Identity)
	a.Instrument(s)
	a.Boolean("diff", false, "Show diff without applying")
	a.Boolean("report", false, "Print identifier-segment frequency report")
	a.Boolean("rename", false, "Variable letter rename mode")
	a.Boolean("summary", false, "One line per modified file")
	a.Boolean(
		"full",
		false,
		"Load the whole module for the naming pass instead of the persisted per-package facts",
	)
	a.String(
		argumentConstant.Root,
		"",
		"Repository root to fix, discovered upward from the working directory when empty",
	)
	a.Parse()
	t := terminal.New(s)
	build_tag.Memoize()
	root, work, f := lint.Root(
		a.GetString(argumentConstant.Root),
		system.WorkDirectory(),
	)

	if f != nil {
		t.Exitf("%s\n", f)
	}

	patterns, e := lint.Patterns(root, work, a.Positionals())

	if e != nil {
		t.Exitf("%s\n", e)
	}

	lint.Header(
		gofixConstant.Identity.Name(),
		root,
		lint.PatternDetail(patterns),
	)

	if a.GetBoolean("report") {
		exitOnFailure(t, gofix.RunReport(root, patterns))

		return
	}

	diff := a.GetBoolean("diff")
	r := output.NewResultsWithDirectory(root)

	if a.GetBoolean("rename") {
		gofix.RunVariableNamingFix(patterns, root, diff, r)
	} else {
		o := option.New()
		o.Root = root
		o.Patterns = patterns
		o.Diff = diff
		o.Full = a.GetBoolean("full")
		home := system.Home()
		o.Index = index.DefaultDirectory(home)
		i := inventory.LoadOptional(inventory.DefaultPath(home))
		o.Replacing = i.Replacing(root)
		o.Ours = i.ModulePaths()
		_, g := gofix.RunDefault(o, r)
		exitOnFailure(t, g)
	}

	if found := output.PrintResults(r.Entries, a.GetBoolean("summary")); found {
		t.Exit(1)
	}
}
