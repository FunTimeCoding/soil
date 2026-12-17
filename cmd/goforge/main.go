package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/github"
	githubFace "github.com/funtimecoding/soil/pkg/github/face"
	"github.com/funtimecoding/soil/pkg/gitlab"
	gitlabFace "github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/goforge"
	goforgeConstant "github.com/funtimecoding/soil/pkg/tool/goforge/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, goforgeConstant.Identity)
			defer func() { s.Flush(recover()) }()
			c := goforge.NewClients()
			c.GitHub = func() githubFace.GitHubClient { return github.NewEnvironment() }
			c.GitLab = func(o ...gitlab.Option) gitlabFace.GitLabClient {
				return gitlab.NewEnvironment(o...)
			}
			o := goforge.New(c)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, goforgeConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
