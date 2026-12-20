package cluster_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
)

func (c *Client) AllLogs(
	x context.Context,
	q request.Logs,
) ([]response.PodLog, error) {
	pods, f := c.pods(x, q.Name, q.Namespace)

	if f != nil {
		return nil, f
	}

	if len(pods) == 0 {
		return nil, not_found.Format(
			"no pods found for %s in %s",
			q.Name,
			q.Namespace,
		)
	}

	result := []response.PodLog{}

	for _, pod := range pods {
		content, g := c.podLogs(
			x,
			pod,
			q.Namespace,
			q.Container,
			q.Tail,
			q.MaximumAge,
			q.Previous,
			q.Timestamps,
		)

		if g != nil {
			result = append(
				result,
				response.PodLog{
					Pod:     pod,
					Content: fmt.Sprintf("error: %s", g),
				},
			)

			continue
		}

		result = append(result, response.PodLog{Pod: pod, Content: content})
	}

	return result, nil
}
