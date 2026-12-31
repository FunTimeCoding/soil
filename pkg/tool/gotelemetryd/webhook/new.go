package webhook

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/metric"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/issue"
)

func New(
	v *issue.Service,
	l *logger.Logger,
	m *metric.Metric,
) *Server {
	return &Server{issue: v, logger: l, metric: m}
}
