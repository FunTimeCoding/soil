package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlas"
	goatlasConstant "github.com/funtimecoding/soil/pkg/tool/goatlas/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/client"
)

func main() {
	s := instrument.NewCommandLine(goatlasConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := goatlas.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, goatlasConstant.Identity)
	argument.CobraExecute(o)
}
