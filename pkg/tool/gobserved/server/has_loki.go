package server

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"

func hasLoki(i *observability_instance.Instance) bool {
	return i.Loki != nil
}
