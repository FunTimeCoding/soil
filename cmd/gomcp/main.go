package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/gomcp"
	gomcpConstant "github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gomcpConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gomcpConstant.Identity)
			a.Instrument(s)
			a.String(
				argumentConstant.Token,
				"",
				"Bearer token for authorization",
			)
			a.Parse()
			gomcp.Run(
				x,
				a.RequiredPositional(0, "URL"),
				a.GetString(argumentConstant.Token),
			)
		},
	)
}
