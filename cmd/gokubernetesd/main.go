package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd"
	gokubernetesdConstant "github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gokubernetesdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gokubernetesdConstant.Identity)
			a.Web()
			a.Boolean(
				argumentConstant.Arm,
				false,
				"Enable write operations against the clusters",
			)
			a.Database()
			a.Metric()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.Arm = a.GetBoolean(argumentConstant.Arm)
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.ArgocdLocator = environment.Optional(
				gokubernetesdConstant.ArgocdLocatorEnvironment,
			)
			path := client_configuration.Path(system.Home())
			o.Clusters = func() map[string]*cluster_client.Client {
				return option.BuildClusters(path)
			}

			if e := gokubernetesd.Run(x, o, s); e != nil {
				system.Exitf(1, "%s\n", e)
			}
		},
	)
}
