package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goansibled"
	goansibledConstant "github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/option"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/client"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goansibledConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goansibledConstant.Identity)
			goansibled.Arguments(a)
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.Repository = a.Required(argumentConstant.Repository)
			o.CloneDirectory = a.Required(argumentConstant.CloneDirectory)
			o.CopyModes = a.GetBoolean(argumentConstant.CopyModes)
			o.AnsibleDirectory = environment.Required(
				goansibledConstant.AnsibleDirectoryEnvironment,
			)
			o.Playbook = a.Slice(argumentConstant.Playbook)
			o.Site = environment.Optional(
				goansibledConstant.AnsibleSiteEnvironment,
			)
			o.Tenant = environment.Optional(
				goansibledConstant.AnsibleTenantEnvironment,
			)
			o.PostgresLocator = a.GetString(argumentConstant.Postgres)
			o.LitePath = a.GetString(argumentConstant.Lite)

			if environment.Exists(gonetboxdConstant.HostEnvironment) {
				o.Inventory = func() face.Client { return client.NewEnvironment() }
			}

			goansibled.Run(x, o, s)
		},
	)
}
