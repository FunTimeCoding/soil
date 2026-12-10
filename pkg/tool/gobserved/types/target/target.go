package target

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/metric"

type Target struct {
	Job       string
	Namespace string
	Metrics   []*metric.Metric
}
