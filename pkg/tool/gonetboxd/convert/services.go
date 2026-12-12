package convert

import (
	"github.com/funtimecoding/soil/pkg/netbox/service"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func Services(v []*service.Service) []*server.Service {
	result := make([]*server.Service, 0, len(v))

	for _, s := range v {
		result = append(result, Service(s))
	}

	return result
}
