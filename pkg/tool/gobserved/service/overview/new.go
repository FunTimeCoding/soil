package overview

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/recorder"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"time"
)

func New(
	a *alert.Service,
	m *metric.Service,
	l *log.Service,
	alerting []string,
	ruling []string,
	n face.EventNotifier,
	r *recorder.Recorder,
	clock func() time.Time,
) *Service {
	return &Service{
		alert:     a,
		metric:    m,
		log:       l,
		instances: alerting,
		ruling:    ruling,
		notifier:  n,
		recorder:  r,
		clock:     clock,
		current:   overview.New(),
	}
}
