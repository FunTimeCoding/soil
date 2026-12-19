package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobreak"
	gobreakConstant "github.com/funtimecoding/soil/pkg/tool/gobreak/constant"
	"os"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gobreakConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gobreakConstant.Identity)
			a.Instrument(s)
			a.Boolean(
				argumentConstant.Notation,
				false,
				"Print the results as JSON",
			)
			a.Parse()
			t := terminal.New(s)
			results, passed, e := gobreak.Run(
				x,
				system.ResolvePath(
					system.WorkDirectory(),
					a.RequiredPositional(
						gobreakConstant.BreakFile,
						gobreakConstant.BreakFileUsage,
					),
				),
			)

			if e != nil {
				t.Exitf(gobreakConstant.ProblemFormat, e)
			}

			missed := gobreak.Report(
				os.Stdout,
				results,
				passed,
				a.GetBoolean(argumentConstant.Notation),
			)

			if missed > 0 {
				t.Exitf(gobreakConstant.MissedFormat, missed)
			}
		},
	)
}
