package client

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/metrics"
	"k8s.io/client-go/rest"
)

func New(
	configuration *rest.Config,
	cluster string,
	o ...Option,
) (*Client, error) {
	d, e := client.NewDynamic(configuration)

	if e != nil {
		return nil, e
	}

	result := &Client{
		cluster:       cluster,
		configuration: configuration,
		client:        client.New(configuration),
		metric:        metrics.New(configuration),
		dynamic:       d,
	}

	for _, p := range o {
		p(result)
	}

	return result, nil
}
