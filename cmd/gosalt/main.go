package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosalt"
	gosaltConstant "github.com/funtimecoding/soil/pkg/tool/gosalt/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gosaltConstant.Identity)
			defer func() { s.Flush(recover()) }()
			o := gosalt.New(system.WorkDirectory(), terminal.New(s))
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gosaltConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
