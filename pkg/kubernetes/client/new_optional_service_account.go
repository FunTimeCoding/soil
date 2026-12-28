package client

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"k8s.io/client-go/rest"
)

func NewOptionalServiceAccount(cluster string) face.KubernetesClient {
	result, e := TryServiceAccount(cluster)

	if errors.Is(e, rest.ErrNotInCluster) {
		return nil
	}

	errors.Panic(e)

	return result
}
