package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/netbox"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gohw"
	gohwConstant "github.com/funtimecoding/soil/pkg/tool/gohw/constant"
	"github.com/funtimecoding/soil/pkg/web/host"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gohwConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gohwConstant.Identity)
			a.Instrument(s)
			a.Parse()
			n := netbox.NewEnvironment()
			defer n.Close()
			gohw.Run(x, n, host.StripDomain(system.Hostname()))
		},
	)
}
