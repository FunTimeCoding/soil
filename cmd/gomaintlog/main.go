package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlog"
	gomaintlogConstant "github.com/funtimecoding/soil/pkg/tool/gomaintlog/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/client"
)

func main() {
	s := instrument.NewCommandLine(gomaintlogConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := client.NewEnvironment()
	defer c.Close()
	o := gomaintlog.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gomaintlogConstant.Identity)
	argument.CobraExecute(o)
}
