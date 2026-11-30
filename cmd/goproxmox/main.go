package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goproxmox"
	goproxmoxConstant "github.com/funtimecoding/soil/pkg/tool/goproxmox/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/client"
)

func main() {
	s := instrument.NewCommandLine(goproxmoxConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := goproxmox.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, goproxmoxConstant.Identity)
	argument.CobraExecute(o)
}
