package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/client"
	gocredentialdConstant "github.com/funtimecoding/soil/pkg/tool/gocredentiald/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd"
	goladybirddConstant "github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/option"
	"path/filepath"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goladybirddConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goladybirddConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Database()
			a.Boolean(
				goladybirddConstant.VisibleArgument,
				false,
				"Show the browser window instead of running headless",
			)
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.Headless = !a.GetBoolean(goladybirddConstant.VisibleArgument)
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.ProfilePath = filepath.Join(
				goladybirddConstant.Identity.StorageDirectory(
					system.Home(),
					false,
				),
				goladybirddConstant.ProfileDirectory,
			)
			o.DownloadDirectory = environment.Required(
				goladybirddConstant.DownloadDirectoryEnvironment,
			)

			if environment.Exists(gocredentialdConstant.HostEnvironment) ||
				environment.Exists(gocredentialdConstant.PortEnvironment) {
				o.Credential = func() face.Client { return client.NewEnvironment() }
			}

			goladybirdd.Run(x, o, s)
		},
	)
}
