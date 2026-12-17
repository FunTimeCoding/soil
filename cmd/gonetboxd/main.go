package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gonetboxdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gonetboxdConstant.Identity)
			a.Web()
			a.Metric()
			a.Database()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.PowerIntent = environment.Exists(
				gonetboxdConstant.PowerIntentEnvironment,
			)
			gonetboxd.Run(x, o, s)
		},
	)
}
