package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd"
	goarcdpsdConstant "github.com/funtimecoding/soil/pkg/tool/goarcdpsd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goarcdpsdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goarcdpsdConstant.Identity)
			a.OptionalMetric()
			a.Parse()
			o := option.New()
			o.LogPath = environment.Required(
				goarcdpsdConstant.LogPathEnvironment,
			)
			o.Metric.Address = a.MetricAddress()
			goarcdpsd.Run(x, o, s)
		},
	)
}
