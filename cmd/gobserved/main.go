package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gobserved"
	gobservedConstant "github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gobservedConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gobservedConstant.Identity)
			a.Web()
			a.Metric()
			a.Inventory()
			a.Database()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.Metric.Address = a.MetricAddress()
			o.Alertmanager = option.BuildAlertmanager()
			o.Inventory = inventory.Load[observability_instance.Instance](
				a.GetString(argumentConstant.Inventory),
			)

			for _, i := range o.Inventory.Instances {
				if i.Grafana != nil && i.Grafana.Writes() {
					o.Dashboards[i.Name] = dashboard.Load(
						system.ResolvePath(
							system.WorkDirectory(),
							i.Grafana.Dashboards,
						),
					)
				}
			}

			gobserved.Run(x, o, s)
		},
	)
}
