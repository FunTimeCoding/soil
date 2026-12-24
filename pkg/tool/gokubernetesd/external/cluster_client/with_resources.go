package cluster_client

import "k8s.io/apimachinery/pkg/apis/meta/v1"

func WithResources(resources []*v1.APIResourceList) Option {
	return func(c *Client) {
		c.resources = resources
	}
}
