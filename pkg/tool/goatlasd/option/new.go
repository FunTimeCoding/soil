package option

import (
	kubernetesClient "github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/cluster_set"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	kubernetes "github.com/funtimecoding/soil/pkg/kubernetes/face"
	netboxClient "github.com/funtimecoding/soil/pkg/tool/gonetboxd/client"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	authorization "github.com/funtimecoding/soil/pkg/web/authorization/client"
)

func New() *Atlas {
	return &Atlas{
		Authorization: authorization.NewEnvironment,
		Netbox: func() netbox.Client {
			return netboxClient.NewEnvironment()
		},
		Kubernetes: func() kubernetes.KubernetesClient {
			if c, e := kubernetesClient.TryServiceAccount(
				kubernetesConstant.ServiceAccountCluster,
			); e == nil {
				return c
			}

			return cluster_set.NewEnvironment()
		},
	}
}
