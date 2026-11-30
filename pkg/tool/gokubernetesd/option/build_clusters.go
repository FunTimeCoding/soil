package option

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"
	kubernetesConstant "github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/cluster"
)

func BuildClusters(configurationPath string) map[string]*cluster.Cluster {
	result := make(map[string]*cluster.Cluster)

	if c, e := client.TryInCluster(kubernetesConstant.InCluster); e == nil {
		result["in-cluster"] = cluster.New(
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

		result[name] = cluster.New(
			name,
			c.Nested(),
			c.Dynamic(),
			c.Configuration(),
		)
	}

	return result
}
