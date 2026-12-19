package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gorenovate"
	gorenovateConstant "github.com/funtimecoding/soil/pkg/tool/gorenovate/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gorenovateConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gorenovateConstant.Identity)
			a.Instrument(s)
			a.Parse()
			found := gorenovate.Run(
				x,
				client.NewEnvironment(),
				system.WorkDirectory(),
			)

			if found {
				terminal.New(s).Exit(1)
			}
		},
	)
}
