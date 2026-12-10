package metric

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

func assemble(
	series *query_result.Result,
	scraped map[string]v1.MetricMetadata,
	named map[string][]v1.Metadata,
	users map[string][]*user.User,
) []*target.Target {
	vector, _ := series.Value.(model.Vector)
	targets := make(map[string]*target.Target)

	for _, sample := range vector {
		job := string(sample.Metric[prometheusConstant.JobLabel])
		namespace := string(sample.Metric[prometheusConstant.NamespaceLabel])
		key := metadataKey(job, namespace, "")
		t, okay := targets[key]

		if !okay {
			t = target.New(job, namespace)
			targets[key] = t
		}

		m := metric.New(string(sample.Metric[prometheusConstant.Name]))
		describe(m, job, namespace, scraped, named)
		m.Users = users[m.Name]
		t.Metrics = append(t.Metrics, m)
	}

	return sortTargets(targets)
}
