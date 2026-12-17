package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goalpine"
	goalpineConstant "github.com/funtimecoding/soil/pkg/tool/goalpine/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/client"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goalpineConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := client.NewEnvironment()
			defer c.Close()
			o := goalpine.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, goalpineConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
