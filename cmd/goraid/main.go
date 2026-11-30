package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goraid"
	goraidConstant "github.com/funtimecoding/soil/pkg/tool/goraid/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/client"
)

func main() {
	s := instrument.NewCommandLine(goraidConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := goraid.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, goraidConstant.Identity)
	argument.CobraExecute(o)
}
