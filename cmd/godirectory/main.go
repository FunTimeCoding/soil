package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/godirectory"
	godirectoryConstant "github.com/funtimecoding/soil/pkg/tool/godirectory/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/client"
)

func main() {
	s := instrument.NewCommandLine(godirectoryConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := godirectory.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, godirectoryConstant.Identity)
	argument.CobraExecute(o)
}
