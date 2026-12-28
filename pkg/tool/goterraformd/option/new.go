package option

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	provisionClient "github.com/funtimecoding/soil/pkg/provision/client"
	provisionFace "github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
)

func New() *Terraform {
	result := &Terraform{
		Executable: constant.Command,
		Cluster: func() face.KubernetesClient {
			return client.NewOptionalServiceAccount(
				kubernetesConstant.ServiceAccountCluster,
			)
		},
	}
	result.DownstreamClients = func() []provisionFace.Client {
		var clients []provisionFace.Client

		for k := range result.Downstream {
			i := &result.Downstream[k]
			clients = append(
				clients,
				provisionClient.New(i.Locator(), i.Authorizer()),
			)
		}

		return clients
	}

	return result
}
