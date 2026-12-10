package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/dashboard_set"
)

func New(
	v *dashboard_set.Set,
	r face.Reporter,
) *Server {
	return &Server{dashboards: v, reporter: r}
}
