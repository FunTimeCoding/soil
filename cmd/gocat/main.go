package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gocat"
	gocatConstant "github.com/funtimecoding/soil/pkg/tool/gocat/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gocatConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gocatConstant.Identity)
			a.Instrument(s)
			a.Parse()
			gocat.Run(system.WorkDirectory())
		},
	)
}
