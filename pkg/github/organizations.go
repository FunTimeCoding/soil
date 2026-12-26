package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/google/go-github/v94/github"
)

func (c *Client) Organizations(
	x context.Context,
	user string,
) ([]*github.Organization, error) {
	result, _, e := c.client.Organizations.List(x, user, nil)

	return result, refusal.Classify(e)
}
