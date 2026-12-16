package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres"
	gopostgresConstant "github.com/funtimecoding/soil/pkg/tool/gopostgres/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/client"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func main() {
	s := instrument.NewCommandLine(gopostgresConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment(stall_client.WithLong())
	defer c.Close()
	o := gopostgres.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gopostgresConstant.Identity)
	argument.CobraExecute(o)
}
