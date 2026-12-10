package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gografana"
	gografanaConstant "github.com/funtimecoding/soil/pkg/tool/gografana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/client"
)

func main() {
	s := instrument.NewCommandLine(gografanaConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gografana.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gografanaConstant.Identity)
	argument.CobraExecute(o)
}
