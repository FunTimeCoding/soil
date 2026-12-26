package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/worker/source_observer"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"
)

func TestPollCountsFailuresPerSource(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	v.Kubernetes.Failure = errors.New("pod list refused")
	y := prometheus.NewRegistry()
	r := memory.New()
	w := source_observer.New(
		v.Service.Collect,
		constant.FixtureInterval,
		logger.New(t.Context()),
		metric.New(y),
		r,
	)
	defer w.Close()
	w.Poll(t.Context())
	assert.NoError(
		t,
		testutil.GatherAndCompare(
			y,
			strings.NewReader(
				`
# HELP atlas_collect_failures_total Cycles a source failed to collect or save
# TYPE atlas_collect_failures_total counter
atlas_collect_failures_total{source="gateway"} 1
atlas_collect_failures_total{source="gopnsensed"} 0
atlas_collect_failures_total{source="goprocessd"} 0
atlas_collect_failures_total{source="kubernetes"} 1
atlas_collect_failures_total{source="netbox"} 0
`,
			),
			"atlas_collect_failures_total",
		),
	)
	assert.Count(t, 2, r.Events())
}

func TestPollReportsNothingForAwayPeer(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	v.Kubernetes.Failure = &net.OpError{
		Op:  "dial",
		Net: "tcp",
		Err: os.NewSyscallError("connect", syscall.ECONNREFUSED),
	}
	r := memory.New()
	w := source_observer.New(
		v.Service.Collect,
		constant.FixtureInterval,
		logger.New(t.Context()),
		metric.New(prometheus.NewRegistry()),
		r,
	)
	defer w.Close()
	w.Poll(t.Context())
	assert.Count(t, 0, r.Events())
}
