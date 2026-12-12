package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gobserved"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/catalog"
	gobservedConstant "github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

func main() {
	s := instrument.New(gobservedConstant.Identity)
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
	o.Inventory = inventory.Load[instance.Instance](
		a.GetString(argumentConstant.Inventory),
	)

	for _, i := range o.Inventory.Instances {
		if i.Grafana != nil && i.Grafana.Writes() {
			o.Dashboards[i.Name] = catalog.Load(
				system.ResolvePath(system.WorkDirectory(), i.Grafana.Dashboards),
			)
		}
	}

	gobserved.Run(o, s)
}
