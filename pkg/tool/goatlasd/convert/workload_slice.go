package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

func WorkloadSlice(v []*workload.Workload) []server.Workload {
	result := []server.Workload{}

	for _, e := range v {
		result = append(result, *Workload(e))
	}

	return result
}
