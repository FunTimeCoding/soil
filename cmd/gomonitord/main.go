package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord"
	gomonitordConstant "github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gomonitordConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gomonitordConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Database()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.LitePath = a.GetString(argumentConstant.Lite)
			gomonitord.Run(x, o, s)
		},
	)
}
