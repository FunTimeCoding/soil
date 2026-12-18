package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/funtimecoding/soil/pkg/github/workflow"
)

func (c *Client) Workflows(
	x context.Context,
	owner string,
	name string,
) ([]*workflow.Workflow, error) {
	result, _, e := c.client.Actions.ListWorkflows(x, owner, name, nil)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return workflow.NewSlice(result.Workflows), nil
}
