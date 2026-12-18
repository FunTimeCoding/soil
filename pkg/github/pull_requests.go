package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/google/go-github/v93/github"
)

func (c *Client) PullRequests(
	x context.Context,
	owner string,
	name string,
) ([]*github.PullRequest, error) {
	result, _, e := c.client.PullRequests.List(x, owner, name, nil)

	return result, refusal.Classify(e)
}
