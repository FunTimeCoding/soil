package webhook

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/metric"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/issue"
)

type Server struct {
	issue  *issue.Service
	logger *logger.Logger
	metric *metric.Metric
}
