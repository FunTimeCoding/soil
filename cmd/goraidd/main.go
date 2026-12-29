package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goraidd"
	goraiddConstant "github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goraiddConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goraiddConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Database()
			a.Parse()
			o := option.New()
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.LogCachePath = "/srv/arcdps-config"
			o.LogPath = "/srv/arcdps-log"
			o.ElitePath = "/srv/elite-insights"
			o.OutputPath = "/srv/gw2-report"
			o.FirstRaidDay = option.Day(
				environment.Optional(goraiddConstant.FirstRaidDayEnvironment),
			)
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			goraidd.Run(x, o, s)
		},
	)
}
