package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goclaude"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	goclaudeConstant "github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func main() {
	s := instrument.NewCommandLine(goclaudeConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	token := t.Required(goclaudeConstant.TokenEnvironment)
	base := locator.Environment(
		goclaudeConstant.HostEnvironment,
		goclaudeConstant.PortEnvironment,
		goclaudeConstant.InsecureEnvironment,
	).String()
	untrusted := environment.Exists(goclaudeConstant.UntrustedEnvironment)
	c := command_context.New(
		t,
		client.New(base, untrusted, token),
		client.New(base, untrusted, token, client.WithLong()),
	)
	defer c.Close()
	o := goclaude.New(c, s.Reporter())
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, goclaudeConstant.Identity)
	argument.CobraExecute(o)
}
