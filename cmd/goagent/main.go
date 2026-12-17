package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goagent"
	goagentConstant "github.com/funtimecoding/soil/pkg/tool/goagent/constant"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/client"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goagentConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := client.NewEnvironment()
			defer c.Close()
			o := goagent.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, goagentConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
