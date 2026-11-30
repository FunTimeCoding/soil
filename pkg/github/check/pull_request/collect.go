package pull_request

import (
	"github.com/funtimecoding/soil/pkg/github/face"
	"github.com/funtimecoding/soil/pkg/github/pull_request"
)

func collect(
	c face.GitHubClient,
	owner string,
) []*pull_request.Request {
	var result []*pull_request.Request

	for _, r := range c.MustRepositories(owner) {
		if r.GetArchived() {
			continue
		}

		result = append(
			result,
			pull_request.NewSlice(c.MustPullRequests(owner, r.GetName()))...,
		)
	}

	return result
}
