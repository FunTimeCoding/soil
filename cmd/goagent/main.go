package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goagent"
	goagentConstant "github.com/funtimecoding/soil/pkg/tool/goagent/constant"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/client"
)

func main() {
	s := instrument.NewCommandLine(goagentConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := goagent.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, goagentConstant.Identity)
	argument.CobraExecute(o)
}
