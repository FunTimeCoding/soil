package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/gochk/check"
	gochkConstant "github.com/funtimecoding/soil/pkg/tool/gochk/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gochkConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gochkConstant.Identity)
			a.Instrument(s)
			a.String(
				argumentConstant.Port,
				"",
				"Port, multiple values separated by comma",
			)
			a.Parse()
			check.Check(x, a.GetString(argumentConstant.Port))
		},
	)
}
