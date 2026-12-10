package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/dashboard_set"
)

type Server struct {
	dashboards *dashboard_set.Set
	reporter   face.Reporter
}
