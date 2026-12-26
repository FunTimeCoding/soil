package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/google/go-github/v94/github"
)

func (c *Client) Repositories(
	x context.Context,
	owner string,
) ([]*github.Repository, error) {
	result, _, e := c.client.Repositories.ListByUser(x, owner, nil)

	return result, refusal.Classify(e)
}
