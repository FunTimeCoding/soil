package github

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/github/refusal"
)

func (c *Client) DeleteTag(
	x context.Context,
	owner string,
	repository string,
	name string,
) error {
	_, e := c.client.Git.DeleteRef(
		x,
		owner,
		repository,
		fmt.Sprintf("refs/tags/%s", name),
	)

	return refusal.Classify(e)
}
