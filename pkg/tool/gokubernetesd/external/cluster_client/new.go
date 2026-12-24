package cluster_client

import (
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func New(
	name string,
	clientset kubernetes.Interface,
	dynamic dynamic.Interface,
	configuration *rest.Config,
	o ...Option,
) *Client {
	result := &Client{
		name:          name,
		clientset:     clientset,
		dynamic:       dynamic,
		configuration: configuration,
	}

	for _, p := range o {
		p(result)
	}

	return result
}
