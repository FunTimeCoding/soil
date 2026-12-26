package client

import "github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"

func NewContext(
	configurationPath string,
	cluster string,
	o ...Option,
) (*Client, error) {
	c, e := client_configuration.NewContext(configurationPath, cluster)

	if e != nil {
		return nil, e
	}

	return New(c, cluster, o...)
}
