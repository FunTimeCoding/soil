package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/workflow"
)

func (c *Client) Workflows(
	_ context.Context,
	_ string,
	_ string,
) ([]*workflow.Workflow, error) {
	return nil, c.Failure
}
