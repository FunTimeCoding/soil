package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite"
	gosqliteConstant "github.com/funtimecoding/soil/pkg/tool/gosqlite/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/client"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gosqliteConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := client.NewEnvironment(stall_client.WithLong())
			defer c.Close()
			o := gosqlite.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gosqliteConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
