package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/hetzner"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goname"
	gonameConstant "github.com/funtimecoding/soil/pkg/tool/goname/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gonameConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := hetzner.NewEnvironment()
			defer c.Close()
			o := goname.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gonameConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
