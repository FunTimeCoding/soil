package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/store_tester"
	"github.com/prometheus/client_golang/prometheus"
	"net/http"
	"testing"
	"time"
)

func TestRefusedSearchEmbeddingIsReportedOnceBySurface(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.FailEmbedding(errors.New("embedder exploded"))
	r := q.Reporter
	c := client_tester.GeneratedClient(t, q.Served())
	answer, e := c.GetSearchWithResponse(
		t.Context(),
		&client.GetSearchParams{Query: "zulu"},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusInternalServerError, answer.StatusCode())
	assert.Count(t, 1, r.Events())
}

func TestMaintenanceReportsUnexpectedEmbeddingFailure(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.FailEmbedding(errors.New("embedder exploded"))
	r := q.Reporter
	l := logger.New(context.Background())
	v := q.Service()
	v.MustPushDocument(
		t.Context(),
		"notes",
		"alfa.md",
		"# Alfa\n\nzulu.\n",
		nil,
	)
	assert.Count(t, 0, r.Events())
	w := operation_clock.New(
		metric.New(prometheus.NewRegistry()).Pruning(v.Maintain),
		l,
		r,
		time.Hour,
	)
	w.Start(t.Context())
	defer w.Close()
	deadline := time.Now().Add(time.Second)

	for time.Now().Before(deadline) && len(r.Events()) == 0 {
		time.Sleep(time.Millisecond)
	}

	assert.Count(t, 1, r.Events())
	assert.StringContains(t, "embedder exploded", r.Events()[0].Error.Error())
}

func TestMaintenanceLeavesQuietEmbeddingRefusalOutOfSentry(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.FailEmbedding(validation.New("input too long"))
	r := q.Reporter
	l := logger.New(context.Background())
	v := q.Service()
	directory := t.TempDir()
	store_tester.New(t).WriteFixture(directory, "alfa.md", "# Alfa\n\nzulu.\n")
	v.AddCollection("notes", directory, constant.DefaultGlob)
	w := operation_clock.New(
		metric.New(prometheus.NewRegistry()).Pruning(v.Maintain),
		l,
		r,
		5*time.Millisecond,
	)
	w.Start(t.Context())
	defer w.Close()
	deadline := time.Now().Add(time.Second)

	for time.Now().Before(deadline) && v.MustStatus().FailedEmbeddings == 0 {
		time.Sleep(time.Millisecond)
	}

	assert.Integer(t, 1, v.MustStatus().FailedEmbeddings)
	assert.Count(t, 0, r.Events())
}
