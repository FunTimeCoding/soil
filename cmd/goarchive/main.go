package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/goarchive"
	goarchiveConstant "github.com/funtimecoding/soil/pkg/tool/goarchive/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goarchiveConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goarchiveConstant.Identity)
			a.Instrument(s)
			a.String(
				"output",
				"",
				"output directory (default: strip archive extension)",
			)
			a.String("password", "", "archive password")
			a.Parse()
			goarchive.Run(
				a.RequiredPositional(0, "file"),
				a.GetString("output"),
				a.GetString("password"),
			)
		},
	)
}
