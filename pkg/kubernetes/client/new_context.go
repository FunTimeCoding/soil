package client

import "github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"

func NewContext(
	configurationPath string,
	cluster string,
) (*Client, error) {
	c, e := client_configuration.NewContext(configurationPath, cluster)

	if e != nil {
		return nil, e
	}

	result, f := FromConfiguration(c, cluster)

	if f != nil {
		return nil, f
	}

	return result, nil
}
