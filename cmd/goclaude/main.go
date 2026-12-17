package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goclaude"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	goclaudeConstant "github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goclaudeConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			token := t.Required(goclaudeConstant.TokenEnvironment)
			l := locator.Environment(
				goclaudeConstant.HostEnvironment,
				goclaudeConstant.PortEnvironment,
				goclaudeConstant.InsecureEnvironment,
			)
			short := []stall_client.Option{}
			long := []stall_client.Option{stall_client.WithLong()}

			if environment.Exists(goclaudeConstant.UntrustedEnvironment) {
				short = append(short, stall_client.WithUntrusted())
				long = append(long, stall_client.WithUntrusted())
			}

			c := command_context.New(
				t,
				client.New(l, bearer.New(token), short...),
				client.New(l, bearer.New(token), long...),
			)
			defer c.Close()
			o := goclaude.New(c, s.Reporter())
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, goclaudeConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
