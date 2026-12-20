package cluster_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) podNames(
	x context.Context,
	namespace string,
	labelSelector string,
) ([]string, error) {
	pods, e := c.Clientset().CoreV1().Pods(namespace).List(
		x,
		v1.ListOptions{LabelSelector: labelSelector},
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	var result []string

	for _, pod := range pods.Items {
		result = append(result, pod.Name)
	}

	return result, nil
}
