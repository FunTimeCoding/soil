package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goprocess"
	goprocessConstant "github.com/funtimecoding/soil/pkg/tool/goprocess/constant"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/client"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/face"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goprocessConstant.Identity)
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
			argument.CobraExecute(x, o)
		},
	)
}
