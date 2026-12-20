package cluster_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"strings"
)

func (c *Client) pods(
	x context.Context,
	name string,
	namespace string,
) ([]string, error) {
	parts := strings.SplitN(name, "/", 2)

	if len(parts) == 1 {
		return []string{name}, nil
	}

	resourceType := parts[0]
	resourceName := parts[1]

	switch resourceType {
	case "deployment":
		return c.deploymentPods(x, resourceName, namespace)
	case "job":
		return c.jobPods(x, resourceName, namespace)
	case "cronjob":
		return c.cronJobPods(x, resourceName, namespace)
	default:
		return nil, validation.New(
			"unsupported resource type for logs: %s (use deployment, job, or cronjob)",
			resourceType,
		)
	}
}
