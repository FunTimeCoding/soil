package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd"
	goatlasdConstant "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/option"
	"time"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goatlasdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goatlasdConstant.Identity)
			a.Web()
			a.Metric()
			a.Database()
			a.Duration(
				argumentConstant.Interval,
				5*time.Minute,
				goatlasdConstant.IntervalUsage,
			)
			a.Duration(
				goatlasdConstant.RetentionArgument,
				7*24*time.Hour,
				goatlasdConstant.RetentionUsage,
			)
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.Interval = a.GetDuration(argumentConstant.Interval)
			o.Retention = a.GetDuration(goatlasdConstant.RetentionArgument)
			peers(o)
			dependencies(o)
			goatlasd.Run(x, o, s)
		},
	)
}
