package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/directory"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/directory/face"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gogated"
	gogatedConstant "github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/option"
)

func main() {
	s := instrument.New(gogatedConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gogatedConstant.Identity)
	a.Web()
	a.Database()
	a.Metric()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.PostgresLocator = a.GetString(argumentConstant.Postgres)
	o.LitePath = a.GetString(argumentConstant.Lite)
	o.Secret = environment.Required(gogatedConstant.SecretEnvironment)
	o.SuperUserMail = environment.Required(
		gogatedConstant.SuperUserMailEnvironment,
	)
	o.SuperUserPassword = environment.Required(
		gogatedConstant.SuperUserPasswordEnvironment,
	)
	o.Issuer = environment.Required(gogatedConstant.IssuerEnvironment)
	o.AdminClientIdentifier = environment.Required(
		gogatedConstant.AdminClientIdentifierEnvironment,
	)
	o.AdminClientSecret = environment.Required(
		gogatedConstant.AdminClientSecretEnvironment,
	)
	o.Read(a)

	if environment.Exists(directoryConstant.HostEnvironment) {
		o.Directory = func() face.DirectoryClient { return directory.NewEnvironment() }
	}

	gogated.Run(o, s)
}
