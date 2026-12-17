package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres"
	gopostgresConstant "github.com/funtimecoding/soil/pkg/tool/gopostgres/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/client"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gopostgresConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := client.NewEnvironment(stall_client.WithLong())
			defer c.Close()
			o := gopostgres.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gopostgresConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
