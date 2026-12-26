package client

import "k8s.io/client-go/kubernetes"

func WithClientset(k kubernetes.Interface) Option {
	return func(c *Client) {
		c.client = k
	}
}
