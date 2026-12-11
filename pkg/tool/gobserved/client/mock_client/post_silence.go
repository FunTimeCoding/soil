package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) PostSilence(
	_ context.Context,
	instance string,
	v client.SilenceRequest,
) (string, error) {
	c.Instances = append(c.Instances, instance)

	if c.Failure != nil {
		return "", c.Failure
	}

	c.Posted = append(c.Posted, v)

	return v.Alert, nil
}
