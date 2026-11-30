package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goband"
	gobandConstant "github.com/funtimecoding/soil/pkg/tool/goband/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/client"
)

func main() {
	s := instrument.NewCommandLine(gobandConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := goband.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gobandConstant.Identity)
	argument.CobraExecute(o)
}
