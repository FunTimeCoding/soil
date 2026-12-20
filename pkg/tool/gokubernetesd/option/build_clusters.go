package option

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
)

func BuildClusters(configurationPath string) map[string]*cluster_client.Client {
	result := make(map[string]*cluster_client.Client)

	if c, e := client.TryServiceAccount(
		kubernetesConstant.ServiceAccountCluster,
	); e == nil {
		result["in-cluster"] = cluster_client.New(
			"in-cluster",
			c.Nested(),
			c.Dynamic(),
			c.Configuration(),
		)
	}

	contexts, e := client_configuration.Contexts(configurationPath)

	if e != nil {
		return result
	}

	for _, name := range contexts {
		if _, exists := result[name]; exists {
			continue
		}

		c, f := client.NewContext(configurationPath, name)

		if f != nil {
			continue
		}

		result[name] = cluster_client.New(
			name,
			c.Nested(),
			c.Dynamic(),
			c.Configuration(),
		)
	}

	return result
}
