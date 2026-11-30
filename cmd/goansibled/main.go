package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goansibled"
	goansibledConstant "github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/option"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/client"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func main() {
	s := instrument.New(goansibledConstant.Identity)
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
	o.Site = environment.Optional(goansibledConstant.AnsibleSiteEnvironment)
	o.PostgresLocator = a.GetString(argumentConstant.Postgres)
	o.LitePath = a.GetString(argumentConstant.Lite)

	if environment.Exists(gonetboxdConstant.HostEnvironment) {
		l := locator.Environment(
			gonetboxdConstant.HostEnvironment,
			gonetboxdConstant.PortEnvironment,
			gonetboxdConstant.InsecureEnvironment,
		)
		token := environment.Required(gonetboxdConstant.TokenEnvironment)
		o.Inventory = func() face.Client { return client.New(l, token) }
	}

	goansibled.Run(o, s)
}
