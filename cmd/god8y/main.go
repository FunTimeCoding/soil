package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/god8y"
	god8yConstant "github.com/funtimecoding/soil/pkg/tool/god8y/constant"
)

func main() {
	s := instrument.NewCommandLine(god8yConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	o := god8y.New(system.WorkDirectory(), t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, god8yConstant.Identity)
	argument.CobraExecute(o)
}
