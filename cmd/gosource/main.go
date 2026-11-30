package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosource"
	gosourceConstant "github.com/funtimecoding/soil/pkg/tool/gosource/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/client"
)

func main() {
	s := instrument.NewCommandLine(gosourceConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gosource.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gosourceConstant.Identity)
	argument.CobraExecute(o)
}
