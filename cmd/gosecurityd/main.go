package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/provision/client"
	"github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	goansibledConstant "github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd"
	gosecuritydConstant "github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/option"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gosecuritydConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gosecuritydConstant.Identity)
			a.Web()
			a.Database()
			a.Duration(
				gosecuritydConstant.SnapshotMaximumAgeArgument,
				gosecuritydConstant.SnapshotMaximumAge,
				gosecuritydConstant.SnapshotMaximumAgeUsage,
			)
			a.Duration(
				gosecuritydConstant.TrackerMaximumAgeArgument,
				gosecuritydConstant.TrackerMaximumAge,
				gosecuritydConstant.TrackerMaximumAgeUsage,
			)
			a.Metric()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.CacheDirectory = gosecuritydConstant.Identity.StorageDirectory(
				system.Home(),
				false,
			)
			o.Page = environment.Optional(webConstant.PublicLocatorEnvironment)
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.SnapshotMaximumAge = a.GetDuration(
				gosecuritydConstant.SnapshotMaximumAgeArgument,
			)
			o.TrackerMaximumAge = a.GetDuration(
				gosecuritydConstant.TrackerMaximumAgeArgument,
			)

			if environment.Exists(goansibledConstant.HostEnvironment) {
				l := locator.Environment(
					goansibledConstant.HostEnvironment,
					goansibledConstant.PortEnvironment,
					goansibledConstant.InsecureEnvironment,
				)
				o.Ansible = func() face.Client {
					return client.New(
						l,
						authorizer.Environment(
							goansibledConstant.TokenEnvironment,
							goansibledConstant.Identity.Name(),
						),
					)
				}
			}

			gosecurityd.Run(x, o, s)
		},
	)
}
