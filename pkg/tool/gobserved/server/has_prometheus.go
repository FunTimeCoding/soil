package server

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"

func hasPrometheus(i *instance.Instance) bool {
	return i.Prometheus != nil
}
