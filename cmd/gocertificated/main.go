package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	gitlabConstant "github.com/funtimecoding/soil/pkg/gitlab/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated"
	gocertificatedConstant "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/option"
)

func main() {
	s := instrument.New(gocertificatedConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gocertificatedConstant.Identity)
	a.Web()
	a.Metric()
	a.Database()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Read(a)
	o.PostgresLocator = a.GetString(argumentConstant.Postgres)
	o.LitePath = a.GetString(argumentConstant.Lite)
	o.Project = environment.Required(gitlabConstant.ProjectNameEnvironment)
	o.Branch = gocertificatedConstant.PublishBranch
	o.AuthorityDirectory = environment.Required(
		gocertificatedConstant.AuthorityDirectoryEnvironment,
	)
	o.SecretAuthority = environment.Required(
		gocertificatedConstant.SecretAuthorityEnvironment,
	)
	o.SecretPath = environment.Required(
		gocertificatedConstant.SecretPathEnvironment,
	)
	gocertificated.Run(o, s)
}
