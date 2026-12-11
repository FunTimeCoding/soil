package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

func New(
	v *dashboard_set.Set,
	m *metric.Service,
	a *alert.Service,
	i *instance.Inventory,
	r face.Reporter,
) *Server {
	return &Server{
		dashboards: v,
		metric:     m,
		alert:      a,
		inventory:  i,
		reporter:   r,
	}
}
