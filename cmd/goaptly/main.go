package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/aptly"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goaptly"
	goaptlyConstant "github.com/funtimecoding/soil/pkg/tool/goaptly/constant"
)

func main() {
	s := instrument.NewCommandLine(goaptlyConstant.Identity)
	defer func() { s.Flush(recover()) }()
	t := terminal.New(s)
	c := aptly.NewEnvironment()
	defer c.Close()
	o := goaptly.New(c, t)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, goaptlyConstant.Identity)
	argument.CobraExecute(o)
}
