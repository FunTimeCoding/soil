package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/store_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
	"time"
)

func TestMaintenanceIndexesWhileEmbedderIsDown(t *testing.T) {
	q := service_tester.New(t)
	q.Embedder.Fail(outage_tester.RefusedDial())
	v := q.Service()
	d := t.TempDir()
	store_tester.New(t).WriteFixture(d, "alfa.md", "# Alfa\n\nzulu.\n")
	v.AddCollection("test", d, constant.DefaultGlob)
	r := memory.New()
	w := operation_clock.New(
		metric.New(prometheus.NewRegistry()).Pruning(v.Maintain),
		logger.New(t.Context()),
		r,
		time.Hour,
	)
	w.Start(t.Context())
	defer w.Close()
	deadline := time.Now().Add(time.Second)

	for time.Now().Before(deadline) && v.MustStatus().TotalDocuments == 0 {
		time.Sleep(time.Millisecond)
	}

	assert.Integer(t, 1, v.MustStatus().TotalDocuments)
	assert.Count(t, 0, r.Events())
}

func TestMaintenanceCountsWhatItPrunes(t *testing.T) {
	v := service_tester.New(t).Service()
	v.MustPushDocument(
		t.Context(),
		"notes",
		"alfa.md",
		"# Alfa\n\nzulu.\n",
		nil,
	)
	v.MustPushDocument(
		t.Context(),
		"notes",
		"alfa.md",
		"# Alfa\n\nyankee.\n",
		nil,
	)
	g := prometheus.NewRegistry()
	w := operation_clock.New(
		metric.New(g).Pruning(v.Maintain),
		logger.New(t.Context()),
		memory.New(),
		time.Hour,
	)
	w.Start(t.Context())
	defer w.Close()
	deadline := time.Now().Add(time.Second)

	for time.Now().Before(deadline) &&
		metric_tester.New(t).Sample(g, "goqueryd_pruned_contents_total", nil) < 1 {
		time.Sleep(time.Millisecond)
	}

	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(g, "goqueryd_pruned_contents_total", nil),
	)
}
