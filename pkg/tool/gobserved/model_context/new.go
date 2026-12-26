package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/instance_tool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/alert_tool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/history_tool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/log_tool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/metric_tool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func New(
	m *metric.Service,
	a *alert.Service,
	g *log.Service,
	h *reader.Reader,
	v *dashboard_set.Set,
	i *observability_instance.Inventory,
	n *selection.Selection,
	r face.Reporter,
	t face.Recorder,
	l *logger.Logger,
) *Server {
	result := &Server{
		logger: l,
		server: server.New(constant.Identity, r).WithInstructions(
			instance_tool.Instructions(constant.Identity, len(i.Instances)),
		).WithRecorder(t).WithSessionEnd(n.Clear).WithLogger(l).Server(),
		dashboards: v,
		instances:  instance_tool.New(i, n, r),
		reporter:   r,
	}
	result.register()
	metric_tool.Register(result.server, m, result.instances, r)
	alert_tool.Register(result.server, a, result.instances, r)
	log_tool.Register(result.server, g, result.instances, r)
	history_tool.Register(result.server, h, r)

	return result
}
