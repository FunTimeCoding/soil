package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/golinkace"
	golinkaceConstant "github.com/funtimecoding/soil/pkg/tool/golinkace/constant"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/client"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, golinkaceConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := client.NewEnvironment()
			defer c.Close()
			o := golinkace.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, golinkaceConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
