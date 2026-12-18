package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/funtimecoding/soil/pkg/github/release"
)

func (c *Client) Releases(
	x context.Context,
	namespace string,
	repository string,
) ([]*release.Release, error) {
	result, _, e := c.client.Repositories.ListReleases(
		x,
		namespace,
		repository,
		nil,
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return release.NewSlice(result), nil
}
