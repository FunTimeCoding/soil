package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopnsense"
	gopnsenseConstant "github.com/funtimecoding/soil/pkg/tool/gopnsense/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/client"
)

func main() {
	s := instrument.NewCommandLine(gopnsenseConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gopnsense.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gopnsenseConstant.Identity)
	argument.CobraExecute(o)
}
