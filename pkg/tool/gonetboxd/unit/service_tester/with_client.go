package service_tester

import "github.com/funtimecoding/soil/pkg/netbox/mock_client"

func WithClient(c *mock_client.Client) Option {
	return func(o *Tester) {
		o.client = c
	}
}
