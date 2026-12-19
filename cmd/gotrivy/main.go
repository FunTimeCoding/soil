package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/tool/gotrivy"
	gotrivyConstant "github.com/funtimecoding/soil/pkg/tool/gotrivy/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gotrivyConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gotrivyConstant.Identity)
			a.Instrument(s)
			a.Parse()
			gotrivy.Run(x, client.NewEnvironment())
		},
	)
}
