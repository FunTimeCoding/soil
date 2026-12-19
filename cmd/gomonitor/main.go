package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/bubbletea"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/fetch"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gomonitor"
	gomonitorConstant "github.com/funtimecoding/soil/pkg/tool/gomonitor/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomonitor/option"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/client"
	gomonitordConstant "github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/face"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gomonitorConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gomonitorConstant.Identity)
			a.Instrument(s)
			a.Boolean(argumentConstant.Connect, false, "Connect to the server")
			a.Boolean(argumentConstant.Once, false, "Run once and exit")
			a.Boolean(
				argumentConstant.DryRun,
				false,
				"Print sources without executing",
			)
			a.Boolean(
				argumentConstant.Parallel,
				false,
				"Run checks in parallel",
			)
			a.Parse()
			o := option.New()
			o.Once = a.GetBoolean(argumentConstant.Once)
			o.Connect = a.GetBoolean(argumentConstant.Connect)
			o.DryRun = a.GetBoolean(argumentConstant.DryRun)
			o.Parallel = a.GetBoolean(argumentConstant.Parallel)
			o.Auto = !environment.Exists(monitorConstant.ManualEnvironment)
			o.Collectors = fetch.List(
				environment.Optional(monitorConstant.PluginEnvironment),
			)
			o.LogPath = bubbletea.LogPath(system.Home(), system.WorkDirectory())
			o.User = system.User().Username
			o.Hostname = system.Hostname()

			if environment.Exists(gomonitordConstant.HostEnvironment) ||
				environment.Exists(gomonitordConstant.PortEnvironment) {
				o.Monitor = func() face.Client { return client.NewEnvironment() }
			}

			gomonitor.Run(x, o, s.Reporter())
		},
	)
}
