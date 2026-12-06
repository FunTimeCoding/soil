package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	golintConstant "github.com/funtimecoding/soil/pkg/tool/golint/constant"
)

func main() {
	s := instrument.NewCommandLine(golintConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(golintConstant.Identity)
	a.Instrument(s)
	a.Boolean(argumentConstant.Fix, false, "Fix concerns that can be fixed")
	a.Boolean(
		argumentConstant.Summary,
		false,
		"Print one line per modified file instead of per-edit detail",
	)
	a.Boolean(
		argumentConstant.Unchecked,
		false,
		"List every unchecked markdown reference sorted by reason, with counts",
	)
	a.String(
		argumentConstant.Skip,
		"",
		"Additional .gitignore lines to skip, comma separated",
	)
	a.String(
		argumentConstant.Root,
		"",
		"Repository root to lint, discovered upward from the working directory when empty",
	)
	a.Boolean(argumentConstant.Verbose, false, "Verbose output")
	a.Parse()
	t := terminal.New(s)
	root, work, f := lint.Root(
		a.GetString(argumentConstant.Root),
		system.WorkDirectory(),
	)

	if f != nil {
		t.Exitf("%s\n", f)
	}

	scopes, e := lint.Scopes(root, work, a.Positionals())

	if e != nil {
		t.Exitf("%s\n", e)
	}

	o := option.New(
		a.GetString(argumentConstant.Skip),
		a.GetBoolean(argumentConstant.Verbose),
	)
	o.Scopes = scopes
	o.Unchecked = a.GetBoolean(argumentConstant.Unchecked)
	o.Fix = a.GetBoolean(argumentConstant.Fix)
	o.Summary = a.GetBoolean(argumentConstant.Summary)

	if found := lint.Lint(golintConstant.Identity.Name(), root, o); found {
		t.Exit(1)
	}
}
