package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd"
	godashboarddConstant "github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/option"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, godashboarddConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(godashboarddConstant.Identity)
			godashboardd.Arguments(a)
			a.Metric()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Board = board_definition.Parse(
				system.MustReadBytesUnsafe(a.GetString(argumentConstant.Board)),
			)
			o.Prometheus = prometheusClient(o.Board)
			o.Argocd = argocdClient(o.Board)
			o.Usage = usageClient(o.Board)
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.Read(a)
			godashboardd.Run(x, o, s)
		},
	)
}
