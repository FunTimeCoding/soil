package goforge

import (
	githubFace "github.com/funtimecoding/soil/pkg/github/face"
	"github.com/funtimecoding/soil/pkg/gitlab"
	gitlabFace "github.com/funtimecoding/soil/pkg/gitlab/face"
)

type Clients struct {
	GitHub func() githubFace.GitHubClient
	GitLab func(o ...gitlab.Option) gitlabFace.GitLabClient
}
