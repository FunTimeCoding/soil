package target

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/metric"

type Target struct {
	Job       string
	Namespace string
	Own       bool
	Favourite bool
	Metrics   []*metric.Metric
}
