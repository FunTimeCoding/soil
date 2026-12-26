package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func New(
	v *dashboard_set.Set,
	m *metric.Service,
	a *alert.Service,
	l *log.Service,
	o *overview.Service,
	h *reader.Reader,
	i *observability_instance.Inventory,
	r face.Reporter,
	t face.Recorder,
) *Server {
	result := &Server{
		dashboards: v,
		metric:     m,
		alert:      a,
		log:        l,
		overview:   o,
		history:    h,
		inventory:  i,
		reporter:   r,
	}
	result.interfaceTree = server.HandlerFromMux(
		server.NewStrictHandler(
			result,
			[]server.StrictMiddlewareFunc{
				web.RecordingMiddleware[server.StrictHandlerFunc](t),
			},
		),
		http.NewServeMux(),
	)

	return result
}
