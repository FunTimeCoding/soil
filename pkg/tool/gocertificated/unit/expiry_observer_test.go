package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/worker/expiry_observer"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
	"time"
)

func TestExpiryObserverFollowsRenewal(t *testing.T) {
	v := service_tester.New(t).Chain()
	y := prometheus.NewRegistry()
	g := expiry_observer.New(
		v.Live,
		time.Minute,
		logger.New(t.Context()),
		memory.New(),
	)
	defer g.Close()
	y.MustRegister(g)
	b := server_tester.LeafBody(
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	predecessor, _, e := v.IssueCertificate(t.Context(), b)
	assert.NoError(t, e)
	g.Poll(t.Context())
	m := metric_tester.New(t)
	label := func(serial string) map[string]string {
		return map[string]string{
			"serial":    serial,
			"subject":   "service",
			"authority": "cluster",
			"kind":      "server",
		}
	}
	assert.Float(
		t,
		float64(predecessor.End.Unix()),
		m.Sample(y, constant.IssuedMetric, label(predecessor.Serial)),
	)
	b.Replaces = &predecessor.Serial
	successor, _, f := v.IssueCertificate(t.Context(), b)
	assert.NoError(t, f)
	g.Poll(t.Context())
	assert.Float(
		t,
		-1,
		m.Sample(y, constant.IssuedMetric, label(predecessor.Serial)),
	)
	assert.Float(
		t,
		float64(successor.End.Unix()),
		m.Sample(y, constant.IssuedMetric, label(successor.Serial)),
	)
}
