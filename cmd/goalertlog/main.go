package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goalertlog"
	goalertlogConstant "github.com/funtimecoding/soil/pkg/tool/goalertlog/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/client"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goalertlogConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := client.NewEnvironment()
			defer c.Close()
			o := goalertlog.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, goalertlogConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
