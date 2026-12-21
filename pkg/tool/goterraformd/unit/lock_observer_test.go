package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unreachable"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/lease"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/lock_observer"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
	"time"
)

func TestScrapeReadsSampleNeverLock(t *testing.T) {
	reads := 0
	var failure error
	held := service_tester.HeldLease(constant.FixtureOtherHolder, time.Now())
	o := lock_observer.New(
		func(context.Context) (*lease.Lease, error) {
			reads++

			if failure != nil {
				return nil, failure
			}

			return held, nil
		},
		time.Hour,
		logger.New(t.Context()),
		memory.New(),
	)
	t.Cleanup(o.Close)
	y := prometheus.NewRegistry()
	y.MustRegister(o)
	m := metric_tester.New(t)
	assert.Float(t, -1, m.Sample(y, constant.LockedMetric, nil))
	assert.Integer(t, 0, reads)
	o.Poll(t.Context())
	assert.Float(t, 1, m.Sample(y, constant.LockedMetric, nil))
	observed := m.Sample(y, constant.ObservedMetric, nil)
	assert.Boolean(t, true, observed > 0)
	assert.Integer(t, 1, reads)
	failure = unreachable.Format("alfa")
	o.Poll(t.Context())
	assert.Float(t, 1, m.Sample(y, constant.LockedMetric, nil))
	assert.Float(t, observed, m.Sample(y, constant.ObservedMetric, nil))
	assert.Integer(t, 2, reads)
}
