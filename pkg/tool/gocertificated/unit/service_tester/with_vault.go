package service_tester

import "github.com/funtimecoding/soil/pkg/tool/gosecretd/client/mock_client"

func WithVault(c *mock_client.Client) Option {
	return func(o *Tester) {
		o.vault = c
	}
}
