package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck"
	gocheckConstant "github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	goclaudeConstant "github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/client"
	gosourcedConstant "github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/face"
)

func main() {
	s := instrument.NewCommandLine(gocheckConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gocheckConstant.Identity)
	a.Instrument(s)
	a.Boolean(
		argumentConstant.Fix,
		false,
		"Apply what golint and gofix can fix instead of reporting it",
	)
	a.String(
		gocheckConstant.Reach,
		"",
		"Check only what a session's changes reach: own for this session, or a session's name",
	)
	a.Boolean(
		gocheckConstant.Fresh,
		false,
		"Check every package again instead of skipping those cached as clean at an unchanged key",
	)
	a.String(
		argumentConstant.Root,
		"",
		"Repository root to check, discovered upward from the working directory when empty",
	)
	a.Boolean(
		argumentConstant.Local,
		false,
		"Run in this process with the lint code on disk instead of asking gosourced",
	)
	a.Parse()
	t := terminal.New(s)
	root, _, f := lint.Root(
		a.GetString(argumentConstant.Root),
		system.WorkDirectory(),
	)

	if f != nil {
		t.Exitf("%s\n", f)
	}

	home := system.Home()
	o := option.New()
	o.Root = root
	o.Fix = a.GetBoolean(argumentConstant.Fix)
	o.Fresh = a.GetBoolean(gocheckConstant.Fresh)
	o.Index = index.DefaultDirectory(home)
	o.Inventory = inventory.LoadOptional(inventory.DefaultPath(home))

	if reach := a.GetString(gocheckConstant.Reach); reach != "" {
		transcript, h := gocheck.Transcript(
			reach,
			environment.Optional(goclaudeConstant.SessionIdentifierEnvironment),
			home,
		)

		if h != nil {
			t.Exitf("%s\n", h)
		}

		o.Transcript = transcript
	}

	if !a.GetBoolean(argumentConstant.Local) &&
		environment.Optional(gosourcedConstant.TokenEnvironment) != "" {
		o.SourceDaemon = func() face.Client { return client.NewEnvironment() }
	}

	result, e := gocheck.Check(o)

	if e != nil {
		t.Exitf("%s\n", e)
	}

	if found := gocheck.Print(result); found {
		t.Exit(1)
	}
}
