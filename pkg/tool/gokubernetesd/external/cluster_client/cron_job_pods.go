package cluster_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) cronJobPods(
	x context.Context,
	name string,
	namespace string,
) ([]string, error) {
	jobs, e := c.Clientset().BatchV1().Jobs(namespace).List(
		x,
		v1.ListOptions{LabelSelector: fmt.Sprintf("job-name=%s", name)},
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	var result []string

	for _, job := range jobs.Items {
		pods, f := c.podNames(
			x,
			namespace,
			fmt.Sprintf("job-name=%s", job.Name),
		)

		if f != nil {
			return nil, f
		}

		result = append(result, pods...)
	}

	return result, nil
}
