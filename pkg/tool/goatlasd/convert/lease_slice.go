package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
)

func LeaseSlice(v []*lease.Lease) []server.Lease {
	result := []server.Lease{}

	for _, e := range v {
		result = append(result, *Lease(e))
	}

	return result
}
