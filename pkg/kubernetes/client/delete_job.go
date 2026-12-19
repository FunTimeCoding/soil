package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) DeleteJob(
	x context.Context,
	namespace string,
	name string,
) error {
	e := c.client.BatchV1().Jobs(namespace).Delete(
		x,
		name,
		v1.DeleteOptions{PropagationPolicy: new(v1.DeletePropagationForeground)},
	)

	if errors.IsNotFound(e) {
		return nil
	}

	return refusal.Classify(e)
}
