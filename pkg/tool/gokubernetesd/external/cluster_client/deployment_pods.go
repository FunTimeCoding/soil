package cluster_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) deploymentPods(
	x context.Context,
	name string,
	namespace string,
) ([]string, error) {
	deployment, e := c.Clientset().AppsV1().Deployments(namespace).Get(
		x,
		name,
		v1.GetOptions{},
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	var selectors []string

	for key, value := range deployment.Spec.Selector.MatchLabels {
		selectors = append(selectors, fmt.Sprintf("%s=%s", key, value))
	}

	return c.podNames(x, namespace, join.Comma(selectors))
}
