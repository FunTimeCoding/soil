package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomemory"
	gomemoryConstant "github.com/funtimecoding/soil/pkg/tool/gomemory/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/client"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gomemoryConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := client.NewEnvironment()
			defer c.Close()
			o := gomemory.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gomemoryConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
