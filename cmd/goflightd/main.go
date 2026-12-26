package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/goflightd"
	goflightdConstant "github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goflightdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goflightdConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Database()
			a.String(
				goflightdConstant.PredicateFlag,
				goflightdConstant.StreamPredicate,
				goflightdConstant.PredicateUsage,
			)
			a.Parse()
			o := option.New()
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.Predicate = a.GetString(goflightdConstant.PredicateFlag)
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			goflightd.Run(x, o, s)
		},
	)
}
