package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/golinkace"
	golinkaceConstant "github.com/funtimecoding/soil/pkg/tool/golinkace/constant"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/client"
)

func main() {
	s := instrument.NewCommandLine(golinkaceConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := golinkace.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, golinkaceConstant.Identity)
	argument.CobraExecute(o)
}
