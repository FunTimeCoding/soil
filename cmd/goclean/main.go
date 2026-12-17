package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/github"
	githubFace "github.com/funtimecoding/soil/pkg/github/face"
	"github.com/funtimecoding/soil/pkg/gitlab"
	gitlabConstant "github.com/funtimecoding/soil/pkg/gitlab/constant"
	gitlabFace "github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/option"
	gocleanConstant "github.com/funtimecoding/soil/pkg/tool/goclean/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gocleanConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gocleanConstant.Identity)
			a.Instrument(s)
			a.Boolean(argumentConstant.Verbose, false, "Verbose output")
			a.Boolean(
				argumentConstant.All,
				false,
				"Delete running and queued pipelines too",
			)
			a.Parse()
			o := option.New()
			o.GitLabHost = environment.Required(gitlabConstant.HostEnvironment)
			o.Verbose = a.GetBoolean(argumentConstant.Verbose)
			o.All = a.GetBoolean(argumentConstant.All)
			o.Directory = system.WorkDirectory()
			o.GitHub = func() githubFace.GitHubClient { return github.NewEnvironment() }
			o.GitLab = func(host string) gitlabFace.GitLabClient {
				return gitlab.New(
					host,
					environment.Required(gitlabConstant.TokenEnvironment),
				)
			}

			if e := clean.Run(x, o); e != nil {
				terminal.New(s).Exitf("%s\n", e)
			}
		},
	)
}
