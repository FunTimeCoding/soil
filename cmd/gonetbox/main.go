package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox"
	gonetboxConstant "github.com/funtimecoding/soil/pkg/tool/gonetbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/client"
)

func main() {
	s := instrument.NewCommandLine(gonetboxConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gonetbox.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gonetboxConstant.Identity)
	argument.CobraExecute(o)
}
