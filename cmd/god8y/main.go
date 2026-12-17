package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/god8y"
	god8yConstant "github.com/funtimecoding/soil/pkg/tool/god8y/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, god8yConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			o := god8y.New(system.WorkDirectory(), t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, god8yConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
