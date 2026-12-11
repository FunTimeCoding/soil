package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/web/view"
)

type Server struct {
	metric       *metric.Service
	instances    []string
	namedGrafana bool
	reporter     face.Reporter
	view         *view.View
}
