package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goreplace"
	goreplaceConstant "github.com/funtimecoding/soil/pkg/tool/goreplace/constant"
	"io"
	"os"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goreplaceConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goreplaceConstant.Identity)
			a.Instrument(s)
			a.Boolean(
				argumentConstant.DryRun,
				false,
				"Print what would change without writing",
			)
			a.Parse()
			path := a.RequiredPositional(0, "FILE")
			input, e := io.ReadAll(os.Stdin)
			errors.PanicOnError(e)
			f := goreplace.Run(
				path,
				string(input),
				a.GetBoolean(argumentConstant.DryRun),
				os.Stdout,
			)

			if f != nil {
				terminal.New(s).Exitf("%s\n", f)
			}
		},
	)
}
