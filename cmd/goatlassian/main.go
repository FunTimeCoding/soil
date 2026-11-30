package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlassian"
	goatlassianConstant "github.com/funtimecoding/soil/pkg/tool/goatlassian/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/client"
)

func main() {
	s := instrument.NewCommandLine(goatlassianConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := goatlassian.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, goatlassianConstant.Identity)
	argument.CobraExecute(o)
}
