package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd"
	gogitlabdConstant "github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/option"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/gitlab_instance"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gogitlabdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gogitlabdConstant.Identity)
			a.Web()
			a.Metric()
			a.Inventory()
			a.Database()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.Connector = client.NewOptional
			o.Page = environment.Optional(webConstant.PublicLocatorEnvironment)
			o.MergeLabel = environment.Optional(
				gogitlabdConstant.DelayedMergeEnvironment,
			)
			o.Inventory = inventory.Load[gitlab_instance.Instance](
				a.GetString(argumentConstant.Inventory),
			)
			gogitlabd.Run(x, o, s)
		},
	)
}
