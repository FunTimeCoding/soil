package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomcp"
	gomcpConstant "github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gomcpConstant.Identity)
			defer func() { s.Flush(recover()) }()
			o := gomcp.New(terminal.New(s))
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gomcpConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
