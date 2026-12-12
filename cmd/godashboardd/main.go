package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/board"
	godashboarddConstant "github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/option"
)

func main() {
	s := instrument.New(godashboarddConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(godashboarddConstant.Identity)
	godashboardd.Arguments(a)
	a.Metric()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Board = board.Load(a.GetString(argumentConstant.Board))
	o.Prometheus = prometheusClient(o.Board)
	o.Argocd = argocdClient(o.Board)
	o.Usage = usageClient(o.Board)
	o.PostgresLocator = a.GetString(argumentConstant.Postgres)
	o.LitePath = a.GetString(argumentConstant.Lite)
	o.Read(a)
	godashboardd.Run(o, s)
}
