package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosecret"
	gosecretConstant "github.com/funtimecoding/soil/pkg/tool/gosecret/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/client"
)

func main() {
	s := instrument.NewCommandLine(gosecretConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gosecret.New(system.WorkDirectory(), c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gosecretConstant.Identity)
	argument.CobraExecute(o)
}
