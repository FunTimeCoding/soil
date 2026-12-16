package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goquery"
	goqueryConstant "github.com/funtimecoding/soil/pkg/tool/goquery/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func main() {
	s := instrument.NewCommandLine(goqueryConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment(stall_client.WithLong())
	defer c.Close()
	o := goquery.New(system.WorkDirectory(), system.Home(), c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, goqueryConstant.Identity)
	argument.CobraExecute(o)
}
