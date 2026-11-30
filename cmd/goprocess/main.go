package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goprocess"
	goprocessConstant "github.com/funtimecoding/soil/pkg/tool/goprocess/constant"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/client"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/face"
)

func main() {
	s := instrument.NewCommandLine(goprocessConstant.Identity)
	defer func() { s.Flush(recover()) }()
	home := system.Home()
	o := goprocess.New(
		system.WorkDirectory(),
		func(procfile string) face.Client {
			return client.NewLocal(home, procfile)
		},
		terminal.New(s),
	)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, goprocessConstant.Identity)
	argument.CobraExecute(o)
}
