package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/metric/success_collector"
	"github.com/funtimecoding/soil/pkg/provision/migrate"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/relational/manual_transaction"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
	"time"
)

func TestClosedSuccessCollectorReadsNothing(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m, "runs")
	s := store.New(m, "runs")
	r := s.NewRun()
	r.Scope = "alfa.yaml"
	r.Status = constant.StoreStatusSuccess
	assert.NoError(t, s.Create(t.Context(), r))
	c := success_collector.New(
		s,
		func() []string { return []string{"alfa.yaml"} },
	)
	c.Start(t.Context())
	c.Close()
	y := prometheus.NewRegistry()
	y.MustRegister(c)
	assert.Float(
		t,
		-1,
		metric_tester.New(t).Sample(
			y,
			constant.LastSuccessMetric,
			map[string]string{"scope": "alfa.yaml"},
		),
	)
}

func TestSuccessScrapeEndsWhileDatabaseIsHeld(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m, "runs")
	c := success_collector.New(
		store.New(m, "runs"),
		func() []string { return []string{"alfa.yaml"} },
	)
	c.Start(t.Context())
	t.Cleanup(c.Close)
	held, e := manual_transaction.New(m)
	assert.NoError(t, e)
	t.Cleanup(func() { assert.NoError(t, held.Rollback()) })
	y := prometheus.NewRegistry()
	y.MustRegister(c)
	gathered := make(chan error, 1)
	go func() {
		_, e := y.Gather()
		gathered <- e
	}()

	select {
	case e := <-gathered:
		assert.Error(t, e)
	case <-time.After(3 * constant.LastSuccessWait):
		t.Fatal("the scrape waited on the held database past its timeout")
	}
}
