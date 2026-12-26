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
			input, e := io.ReadAll(os.Stdin)
			errors.Panic(e)
			dryRun := a.GetBoolean(argumentConstant.DryRun)
			var f error

			if path := a.PositionalFallback(0, ""); path != "" {
				f = goreplace.Run(path, string(input), dryRun, os.Stdout)
			} else {
				f = goreplace.RunFiles(string(input), dryRun, os.Stdout)
			}

			if f != nil {
				terminal.New(s).Exitf("%s\n", f)
			}
		},
	)
}
