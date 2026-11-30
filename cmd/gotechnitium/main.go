package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/technitium"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gotechnitium"
	gotechnitiumConstant "github.com/funtimecoding/soil/pkg/tool/gotechnitium/constant"
)

func main() {
	s := instrument.NewCommandLine(gotechnitiumConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := technitium.NewEnvironment()
	defer c.Close()
	o := gotechnitium.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gotechnitiumConstant.Identity)
	argument.CobraExecute(o)
}
