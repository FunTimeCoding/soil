package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd"
	gofirefoxdConstant "github.com/funtimecoding/soil/pkg/tool/gofirefoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/option"
	"github.com/funtimecoding/soil/pkg/web"
	"os"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gofirefoxdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gofirefoxdConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Integer(
				gofirefoxdConstant.BridgePortFlag,
				6125,
				"WebSocket bridge port for extension",
			)
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.DownloadDirectory = environment.Fallback(
				gofirefoxdConstant.DownloadDirectoryEnvironment,
				os.TempDir(),
			)
			o.Bridge.Address = web.AddressPort(
				a.RequiredInteger(gofirefoxdConstant.BridgePortFlag),
			)
			gofirefoxd.Run(x, o, s)
		},
	)
}
