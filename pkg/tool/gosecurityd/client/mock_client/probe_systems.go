package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/client"
)

func (c *Client) ProbeSystems(
	_ context.Context,
	_ string,
) (*client.ProbeResult, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.failure != nil {
		return nil, c.failure
	}

	return &client.ProbeResult{Hosts: []client.ProbeOutcome{}}, nil
}
