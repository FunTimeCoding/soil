package server

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"

func hasPrometheus(i *observability_instance.Instance) bool {
	return i.Prometheus != nil
}
