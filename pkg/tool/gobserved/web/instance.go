package web

import (
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"net/url"
)

func (s *Server) instance(values url.Values) string {
	if result := values.Get(inventoryConstant.InstanceParameter); result != "" {
		return result
	}

	return s.instances[0]
}
