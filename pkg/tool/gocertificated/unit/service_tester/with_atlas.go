package service_tester

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/client/mock_client"

func WithAtlas(c *mock_client.Client) Option {
	return func(o *Tester) {
		o.atlas = c
	}
}
