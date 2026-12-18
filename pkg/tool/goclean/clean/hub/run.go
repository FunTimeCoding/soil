package hub

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	githubConstant "github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/github/face"
)

func Run(
	x context.Context,
	c face.GitHubClient,
	namespace string,
	repository string,
) {
	for _, r := range c.MustProjectRuns(x, namespace, repository) {
		if r.Status != githubConstant.CompletedStatus {
			continue
		}

		console.Format("Delete run: %d\n", r.Identifier)
		c.MustDeleteRun(x, namespace, repository, r.Identifier)
	}
}
