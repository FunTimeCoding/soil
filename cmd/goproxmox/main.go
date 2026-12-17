package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goproxmox"
	goproxmoxConstant "github.com/funtimecoding/soil/pkg/tool/goproxmox/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/client"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goproxmoxConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := client.NewEnvironment()
			defer c.Close()
			o := goproxmox.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, goproxmoxConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
