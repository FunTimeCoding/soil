package cluster_set

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"
)

func New(
	configurationPath string,
	clusters []string,
	o ...client.Option,
) *Set {
	current, e := client_configuration.CurrentContext(configurationPath)
	errors.Panic(e)
	c, e := client.NewContext(configurationPath, current, o...)
	errors.Panic(e)
	result := &Set{Client: c}

	if len(clusters) == 0 {
		names, f := client_configuration.Contexts(configurationPath)
		errors.Panic(f)
		clusters = client_configuration.DropExtended(names)
	}

	for _, l := range clusters {
		k, f := client.NewContext(configurationPath, l, o...)

		if f != nil {
			continue
		}

		result.clusters = append(result.clusters, k)
	}

	return result
}
