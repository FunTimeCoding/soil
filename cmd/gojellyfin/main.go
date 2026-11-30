package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfin"
	gojellyfinConstant "github.com/funtimecoding/soil/pkg/tool/gojellyfin/constant"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/client"
)

func main() {
	s := instrument.NewCommandLine(gojellyfinConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gojellyfin.New(c, s.Recorder(), t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gojellyfinConstant.Identity)
	argument.CobraExecute(o)
}
