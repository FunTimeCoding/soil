package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/collector_tester"
	"testing"
)

func TestDaemonServiceCollectsThroughOptionClients(t *testing.T) {
	s := base.New(t)
	s.SeedInventory()
	collector_tester.AddProcess(s.Process, constant.FixtureService, true)
	_, e := s.Daemon().Service().Collect(t.Context())
	assert.NoError(t, e)
	workloads, f := s.Daemon().Service().Workloads(
		t.Context(),
		workload_filter.New().Source(constant.SourceProcess),
	)
	assert.NoError(t, f)
	assert.Count(t, 1, workloads)
	assert.String(t, "echo", workloads[0].HostName)
}
