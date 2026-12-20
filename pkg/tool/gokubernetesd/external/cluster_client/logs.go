package cluster_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/ambiguous_pods"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
)

func (c *Client) Logs(
	x context.Context,
	q request.Logs,
) (string, error) {
	pods, f := c.pods(x, q.Name, q.Namespace)

	if f != nil {
		return "", f
	}

	if len(pods) == 0 {
		return "", not_found.Format(
			"no pods found for %s in %s",
			q.Name,
			q.Namespace,
		)
	}

	if len(pods) > 1 {
		return "", ambiguous_pods.New(q.Name, pods)
	}

	return c.podLogs(
		x,
		pods[0],
		q.Namespace,
		q.Container,
		q.Tail,
		q.MaximumAge,
		q.Previous,
		q.Timestamps,
	)
}
