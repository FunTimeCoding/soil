package cluster_client

import (
	"context"
	"fmt"
)

func (c *Client) jobPods(
	x context.Context,
	name string,
	namespace string,
) ([]string, error) {
	return c.podNames(x, namespace, fmt.Sprintf("job-name=%s", name))
}
