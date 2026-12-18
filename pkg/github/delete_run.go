package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/refusal"
)

func (c *Client) DeleteRun(
	x context.Context,
	owner string,
	name string,
	run int64,
) error {
	_, e := c.client.Actions.DeleteWorkflowRun(x, owner, name, run)

	return refusal.Classify(e)
}
