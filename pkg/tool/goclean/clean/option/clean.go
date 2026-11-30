package option

import (
	github "github.com/funtimecoding/soil/pkg/github/face"
	gitlab "github.com/funtimecoding/soil/pkg/gitlab/face"
)

type Clean struct {
	Verbose    bool
	All        bool
	GitLabHost string
	Directory  string
	GitHub     func() github.GitHubClient
	GitLab     func(host string) gitlab.GitLabClient
}
