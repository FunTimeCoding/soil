package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck"
	gocheckConstant "github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	goclaudeConstant "github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/client"
	gosourcedConstant "github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/face"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gocheckConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			var daemon func() face.Client

			if environment.Exists(gosourcedConstant.HostEnvironment) ||
				environment.Exists(gosourcedConstant.PortEnvironment) {
				daemon = func() face.Client { return client.NewEnvironment() }
			}

			o := gocheck.New(
				t,
				option.NewInvocation(
					system.WorkDirectory(),
					system.Home(),
					environment.Optional(
						goclaudeConstant.SessionIdentifierEnvironment,
					),
					daemon,
				),
			)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gocheckConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
