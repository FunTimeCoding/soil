package overview

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
)

func New(
	a *alert.Service,
	m *metric.Service,
	l *log.Service,
	alerting []string,
	ruling []string,
	n face.EventNotifier,
) *Service {
	return &Service{
		alert:     a,
		metric:    m,
		log:       l,
		instances: alerting,
		ruling:    ruling,
		notifier:  n,
		current:   overview.New(),
	}
}
