package client

import "k8s.io/client-go/dynamic"

func WithDynamic(d dynamic.Interface) Option {
	return func(c *Client) {
		c.dynamic = d
	}
}
