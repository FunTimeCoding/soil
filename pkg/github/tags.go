package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/google/go-github/v93/github"
)

func (c *Client) Tags(
	x context.Context,
	owner string,
	repository string,
) ([]*github.RepositoryTag, error) {
	result, _, e := c.client.Repositories.ListTags(
		x,
		owner,
		repository,
		&github.ListOptions{PerPage: 1000},
	)

	return result, refusal.Classify(e)
}
