package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"slices"
)

func (c *Client) DeleteIssue(
	_ context.Context,
	_ string,
	identifier string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	i := c.issueIndex(identifier)

	if i < 0 {
		return not_found.New("issue", identifier)
	}

	c.issues = slices.Delete(c.issues, i, i+1)

	return nil
}
