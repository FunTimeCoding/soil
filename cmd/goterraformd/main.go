package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/inventory"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/provision/types/downstream_instance"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd"
	goterraformdConstant "github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/option"
	"strings"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goterraformdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goterraformdConstant.Identity)
			a.Web()
			a.Metric()
			a.Database()
			a.Repository()
			a.CloneDirectory()
			a.CopyModes()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.Repository = a.Required(argumentConstant.Repository)
			o.CloneDirectory = a.Required(argumentConstant.CloneDirectory)
			o.CopyModes = a.GetBoolean(argumentConstant.CopyModes)
			o.TerraformDirectory = environment.Required(
				goterraformdConstant.TerraformDirectoryEnvironment,
			)
			o.Hostname = system.Hostname()

			if system.FileExists(kubernetesConstant.NamespacePath) {
				o.Namespace = strings.TrimSpace(
					system.MustReadFileUnsafe(kubernetesConstant.NamespacePath),
				)
			}

			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.StateNamespace = environment.Fallback(
				goterraformdConstant.StateNamespaceEnvironment,
				goterraformdConstant.StateNamespace,
			)
			o.StateLease = environment.Fallback(
				goterraformdConstant.StateLeaseEnvironment,
				goterraformdConstant.StateLease,
			)

			if path := environment.Optional(
				goterraformdConstant.DownstreamPathEnvironment,
			); path != "" {
				o.Downstream = inventory.Load[downstream_instance.Instance](
					path,
				).Instances
			}

			goterraformd.Run(x, o, s)
		},
	)
}
