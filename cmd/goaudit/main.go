package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goaudit"
	goauditConstant "github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/option"
)

func main() {
	s := instrument.NewCommandLine(goauditConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(goauditConstant.Identity)
	a.Instrument(s)
	a.Boolean(
		argumentConstant.Table,
		false,
		"Print compliance tables instead of lint-style concerns",
	)
	a.Boolean(argumentConstant.Web, false, "Print what each web frontend uses")
	a.Boolean(
		goauditConstant.DaemonFlag,
		false,
		"Report lifecycle daemons without daemon/ (default on where strata/tool/goaudit.yaml sets daemon: true)",
	)
	a.Parse()
	t := terminal.New(s)
	directory := system.WorkDirectory()
	roots, e := goaudit.Roots(a.Positionals(), directory)

	if e != nil {
		t.Exitf("%s\n", e)
	}

	o := option.New()
	o.Roots = roots
	o.WorkDirectory = directory
	o.Table = a.GetBoolean(argumentConstant.Table)
	o.Web = a.GetBoolean(argumentConstant.Web)
	o.Daemon = a.GetBoolean(goauditConstant.DaemonFlag)

	if found := goaudit.Run(o); found {
		t.Exit(1)
	}
}
