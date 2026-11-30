package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosublime"
	gosublimeConstant "github.com/funtimecoding/soil/pkg/tool/gosublime/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/client"
)

func main() {
	s := instrument.NewCommandLine(gosublimeConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gosublime.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gosublimeConstant.Identity)
	argument.CobraExecute(o)
}
