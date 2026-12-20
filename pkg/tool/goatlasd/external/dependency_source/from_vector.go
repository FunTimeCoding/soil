package dependency_source

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/prometheus/common/model"
)

func FromVector(v model.Vector) []*dependency.Dependency {
	var result []*dependency.Dependency
	seen := map[[2]string]bool{}

	for _, s := range v {
		job := string(s.Metric[constant.JobLabel])
		peer := string(s.Metric[constant.PeerLabel])
		host := string(s.Metric[constant.HostLabel])

		if job == "" || peer == "" || host == "" {
			continue
		}

		key := [2]string{job, peer}

		if seen[key] {
			continue
		}

		seen[key] = true
		result = append(result, dependency.New(job, peer, host))
	}

	return result
}
