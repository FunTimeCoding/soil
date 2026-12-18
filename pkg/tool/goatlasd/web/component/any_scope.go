package component

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"

func AnyScope(v []*workload.Workload) bool {
	for _, p := range v {
		if p.Scope != "" {
			return true
		}
	}

	return false
}
