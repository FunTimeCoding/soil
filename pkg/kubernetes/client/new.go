package client

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"
)

func New(
	configurationPath string,
	clusters []string,
) *Client {
	current, e := client_configuration.CurrentContext(configurationPath)
	errors.PanicOnError(e)
	result, e := FromConfiguration(
		client_configuration.New(configurationPath),
		current,
	)
	errors.PanicOnError(e)

	if len(clusters) == 0 {
		names, f := client_configuration.Contexts(configurationPath)
		errors.PanicOnError(f)
		clusters = client_configuration.DropExtended(names)
	}

	for _, l := range clusters {
		c, f := NewContext(configurationPath, l)

		if f != nil {
			continue
		}

		result.clients[l] = c
	}

	return result
}
