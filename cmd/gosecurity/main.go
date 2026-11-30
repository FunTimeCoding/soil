package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosecurity"
	gosecurityConstant "github.com/funtimecoding/soil/pkg/tool/gosecurity/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/client"
)

func main() {
	s := instrument.NewCommandLine(gosecurityConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gosecurity.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gosecurityConstant.Identity)
	argument.CobraExecute(o)
}
