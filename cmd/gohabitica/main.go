package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gohabitica"
	gohabiticaConstant "github.com/funtimecoding/soil/pkg/tool/gohabitica/constant"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/client"
)

func main() {
	s := instrument.NewCommandLine(gohabiticaConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gohabitica.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gohabiticaConstant.Identity)
	argument.CobraExecute(o)
}
