package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"sort"
)

func (s *Service) Clusters() []*cluster_client.Client {
	var result []*cluster_client.Client

	for _, c := range s.clusters {
		result = append(result, c)
	}

	sort.Slice(
		result,
		func(i, j int) bool {
			return result[i].Name() < result[j].Name()
		},
	)

	return result
}
