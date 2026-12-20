package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/openbao/status"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/worker/seal_observer"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"github.com/prometheus/client_golang/prometheus"
	"net/http"
	"testing"
	"time"
)

func TestSealObserverReportsUnsealedStore(t *testing.T) {
	y := prometheus.NewRegistry()
	owned := seal_observer.New(
		service_tester.New(t).Service().Status,
		logger.New(context.Background()),
		memory.New(),
	)
	defer owned.Close()
	y.MustRegister(owned)
	owned.Poll(t.Context())
	assert.Float(
		t,
		0,
		metric_tester.New(t).Sample(y, constant.SealedGauge, nil),
	)
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(y, constant.ReachableGauge, nil),
	)
}

func TestSealObserverReportsSealedStore(t *testing.T) {
	y := prometheus.NewRegistry()
	o := service_tester.New(t)
	o.Source.Seal()
	owned := seal_observer.New(
		o.Service().Status,
		logger.New(context.Background()),
		memory.New(),
	)
	defer owned.Close()
	y.MustRegister(owned)
	owned.Poll(t.Context())
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(y, constant.SealedGauge, nil),
	)
}

func TestSealObserverReportsUnreachableStore(t *testing.T) {
	y := prometheus.NewRegistry()
	o := service_tester.New(t)
	o.Source.FailHealth(errors.New("connection refused"))
	owned := seal_observer.New(
		o.Service().Status,
		logger.New(context.Background()),
		memory.New(),
	)
	defer owned.Close()
	y.MustRegister(owned)
	owned.Poll(t.Context())
	assert.Float(
		t,
		0,
		metric_tester.New(t).Sample(y, constant.ReachableGauge, nil),
	)
}

func TestSealObserverReportsSealedStoreWhileGuardIsOpen(t *testing.T) {
	s := base.New(t)
	s.Source.Failure = outage_tester.RefusedDial()
	answer, e := s.GeneratedClient().ListSecretsWithResponse(
		t.Context(),
		&client.ListSecretsParams{},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusServiceUnavailable, answer.StatusCode())
	s.Source.Failure = nil
	s.Source.Seal()
	s.Observer().Poll(t.Context())
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(s.Registry, constant.SealedGauge, nil),
	)
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(s.Registry, constant.ReachableGauge, nil),
	)
}

func TestSealObserverCloseCancelsTickInFlight(t *testing.T) {
	entered := make(chan struct{})
	w := seal_observer.New(
		func(x context.Context) (*status.Status, error) {
			close(entered)
			<-x.Done()

			return nil, x.Err()
		},
		logger.New(context.Background()),
		memory.New(),
	)
	w.Start(t.Context())
	<-entered
	closed := make(chan struct{})
	go func() {
		w.Close()
		close(closed)
	}()

	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("Close waited on a poll it should have cancelled")
	}
}
