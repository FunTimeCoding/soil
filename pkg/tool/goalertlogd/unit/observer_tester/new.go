package observer_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/worker/alert_observer"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

func New(
	t *testing.T,
	o ...service_tester.Option,
) *Tester {
	t.Helper()
	s := service_tester.New(t, o...)
	v := s.Service()
	y := prometheus.NewRegistry()
	w := alert_observer.New(
		v.Record,
		constant.PollInterval,
		logger.New(t.Context()),
		s.Reporter,
	)
	y.MustRegister(w)
	t.Cleanup(w.Close)

	return &Tester{
		Service:      v,
		Observer:     w,
		Alertmanager: s.Alertmanager,
		Reporter:     s.Reporter,
		Registry:     y,
		Path:         s.Path,
		t:            t,
	}
}
