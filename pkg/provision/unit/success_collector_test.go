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
	"github.com/prometheus/client_golang/prometheus"
	"testing"
	"time"
)

func TestSuccessCollectorReadsLoopScopes(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m, "runs")
	s := store.New(m, "runs")
	done := time.Now().Add(-time.Hour).Truncate(time.Second)
	scopes := []string{"alfa.yaml", "bravo.yaml", "module.charlie"}
	outcomes := []string{
		constant.StoreStatusSuccess,
		constant.StoreStatusError,
		constant.StoreStatusSuccess,
	}

	for i, scope := range scopes {
		r := s.NewRun()
		r.Scope = scope
		r.Status = outcomes[i]
		r.CreateTime = done
		assert.NoError(t, s.Create(t.Context(), r))
	}

	c := success_collector.New(
		s,
		func() []string { return []string{"alfa.yaml", "bravo.yaml"} },
	)
	c.Start(t.Context())
	t.Cleanup(c.Close)
	r := prometheus.NewRegistry()
	r.MustRegister(c)
	o := metric_tester.New(t)
	name := constant.LastSuccessMetric
	assert.Float(
		t,
		float64(done.Unix()),
		o.Sample(r, name, map[string]string{"scope": "alfa.yaml"}),
	)
	assert.Float(
		t,
		0,
		o.Sample(r, name, map[string]string{"scope": "bravo.yaml"}),
	)
	assert.Float(
		t,
		-1,
		o.Sample(r, name, map[string]string{"scope": "module.charlie"}),
	)
}

func TestRecentKeepsOnlyGivenStatus(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m, "runs")
	s := store.New(m, "runs")

	for _, status := range []string{
		constant.StoreStatusSuccess,
		constant.StoreStatusError,
		constant.StoreStatusSuccess,
	} {
		r := s.NewRun()
		r.Status = status
		assert.NoError(t, s.Create(t.Context(), r))
	}

	failed, e := s.Recent(t.Context(), 10, constant.StoreStatusError)
	assert.NoError(t, e)
	assert.Count(t, 1, failed)
	assert.String(t, "error", failed[0].Status)
	every, f := s.Recent(t.Context(), 10, "")
	assert.NoError(t, f)
	assert.Count(t, 3, every)
}
