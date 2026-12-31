package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/gitlab"
	gitlabConstant "github.com/funtimecoding/soil/pkg/gitlab/constant"
	gitlabFace "github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/client"
	goatlasdConstant "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated"
	gocertificatedConstant "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/option"
	gosecretd "github.com/funtimecoding/soil/pkg/tool/gosecretd/client"
	gosecretdConstant "github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	gosecretdFace "github.com/funtimecoding/soil/pkg/tool/gosecretd/face"
	authorization "github.com/funtimecoding/soil/pkg/web/authorization/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gocertificatedConstant.Identity)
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

			if environment.Complete(
				webConstant.AuthorizationIssuerEnvironment,
				webConstant.AuthorizationClientIdentifierEnvironment,
				webConstant.AuthorizationClientSecretEnvironment,
				webConstant.AuthorizationEncryptionSecretEnvironment,
				webConstant.PublicLocatorEnvironment,
			) {
				o.Authorization = authorization.NewEnvironment
			}

			if environment.Complete(
				gitlabConstant.HostEnvironment,
				gitlabConstant.TokenEnvironment,
				gitlabConstant.ProjectNameEnvironment,
				gocertificatedConstant.AuthorityDirectoryEnvironment,
				gocertificatedConstant.SecretAuthorityEnvironment,
				gocertificatedConstant.SecretPathEnvironment,
			) {
				o.Forge = func() gitlabFace.GitLabClient {
					return gitlab.NewEnvironment()
				}
				o.Project = environment.Required(
					gitlabConstant.ProjectNameEnvironment,
				)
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
			}

			if environment.Exists(goatlasdConstant.HostEnvironment) {
				o.Atlas = func() face.Client { return client.NewEnvironment() }
			}

			if environment.Exists(gosecretdConstant.HostEnvironment) {
				o.Vault = func() gosecretdFace.Client {
					return gosecretd.NewServiceAccount()
				}
				o.VaultAuthority = environment.Required(
					gocertificatedConstant.VaultAuthorityEnvironment,
				)
			}

			gocertificated.Run(x, o, s)
		},
	)
}
