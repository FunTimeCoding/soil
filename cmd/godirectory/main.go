package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/godirectory"
	godirectoryConstant "github.com/funtimecoding/soil/pkg/tool/godirectory/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/client"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, godirectoryConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := client.NewEnvironment()
			defer c.Close()
			o := godirectory.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, godirectoryConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
