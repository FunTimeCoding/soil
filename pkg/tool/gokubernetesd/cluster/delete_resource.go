package cluster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
	"k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Cluster) DeleteResource(
	x context.Context,
	resourceType string,
	name string,
	namespace string,
) error {
	gvr, namespaced, f := c.ResolveResource(resourceType)

	if f != nil {
		return f
	}

	if namespace == "" {
		namespace = "default"
	}

	if namespaced {
		return refusal.Classify(
			c.Dynamic().Resource(gvr).Namespace(namespace).Delete(
				x,
				name,
				v1.DeleteOptions{},
			),
		)
	}

	return refusal.Classify(
		c.Dynamic().Resource(gvr).Delete(x, name, v1.DeleteOptions{}),
	)
}
