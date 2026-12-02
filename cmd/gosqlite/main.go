package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite"
	gosqliteConstant "github.com/funtimecoding/soil/pkg/tool/gosqlite/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/client"
)

func main() {
	s := instrument.NewCommandLine(gosqliteConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment(client.WithLong())
	defer c.Close()
	o := gosqlite.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gosqliteConstant.Identity)
	argument.CobraExecute(o)
}
