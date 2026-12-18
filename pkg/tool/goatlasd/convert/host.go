package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store/result"
)

func Host(v *result.Host) *server.Host {
	return &server.Host{
		Name:       v.Name,
		Kind:       v.Kind,
		Identifier: &v.Identifier,
		Count:      v.Count,
	}
}
