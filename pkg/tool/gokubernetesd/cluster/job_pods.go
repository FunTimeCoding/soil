package cluster

import (
	"context"
	"fmt"
)

func (c *Cluster) jobPods(
	x context.Context,
	name string,
	namespace string,
) ([]string, error) {
	return c.podNames(x, namespace, fmt.Sprintf("job-name=%s", name))
}
