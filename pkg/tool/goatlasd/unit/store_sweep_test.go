package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/store_tester"
	"testing"
	"time"
)

func TestSweepRemovesOnlyStaleWorkloads(t *testing.T) {
	o := store_tester.New(t)
	now := time.Now()
	o.Save(constant.SourceKubernetes, constant.FixtureService, now)
	o.Save(constant.SourceKubernetes, "retired", now.Add(-8*24*time.Hour))
	swept, e := o.Store.SweepWorkloads(
		t.Context(),
		constant.SourceKubernetes,
		now.Add(-7*24*time.Hour),
	)
	assert.NoError(t, e)
	assert.Integer(t, int64(1), swept)
	remaining, f := o.Store.Workloads(t.Context(), workload_filter.New())
	assert.NoError(t, f)
	assert.Count(t, 1, remaining)
	assert.String(t, "relay", remaining[0].Name)
}

func TestSweepLeavesOtherSources(t *testing.T) {
	o := store_tester.New(t)
	now := time.Now()
	o.Save(constant.SourceProcess, "gosublimed", now.Add(-8*24*time.Hour))
	swept, e := o.Store.SweepWorkloads(
		t.Context(),
		constant.SourceKubernetes,
		now.Add(-7*24*time.Hour),
	)
	assert.NoError(t, e)
	assert.Integer(t, int64(0), swept)
	remaining, f := o.Store.Workloads(t.Context(), workload_filter.New())
	assert.NoError(t, f)
	assert.Count(t, 1, remaining)
}

func TestSaveWorkloadUpsertsOnAttribution(t *testing.T) {
	o := store_tester.New(t)
	now := time.Now()
	o.Save(constant.SourceKubernetes, constant.FixtureService, now)
	o.Save(
		constant.SourceKubernetes,
		constant.FixtureService,
		now.Add(time.Minute),
	)
	remaining, e := o.Store.Workloads(t.Context(), workload_filter.New())
	assert.NoError(t, e)
	assert.Count(t, 1, remaining)
}
