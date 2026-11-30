package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomemory"
	gomemoryConstant "github.com/funtimecoding/soil/pkg/tool/gomemory/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/client"
)

func main() {
	s := instrument.NewCommandLine(gomemoryConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gomemory.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gomemoryConstant.Identity)
	argument.CobraExecute(o)
}
