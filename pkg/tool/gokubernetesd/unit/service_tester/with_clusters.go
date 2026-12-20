package service_tester

import "github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"

func WithClusters(clusters map[string]*cluster_client.Client) Option {
	return func(o *Tester) {
		o.clusters = clusters
	}
}
