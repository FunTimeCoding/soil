package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store/result"
)

func HostSlice(v []*result.Host) []server.Host {
	result := []server.Host{}

	for _, e := range v {
		result = append(result, *Host(e))
	}

	return result
}
