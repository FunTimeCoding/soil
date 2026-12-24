package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/collector_tester"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/service_tester"
	"testing"
)

func TestCollectKeepsSourcesAfterFailingOne(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	v.Kubernetes.Failure = errors.New("pod list refused")
	collector_tester.AddProcess(v.Process, constant.FixtureService, true)
	outcomes, e := v.Service.Collect(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 4, outcomes)
	assert.Error(t, outcomes[0].Error)
	assert.NoError(t, outcomes[2].Error)
	assert.Integer(t, 1, outcomes[2].Count)
	workloads, f := v.Service.Workloads(
		t.Context(),
		workload_filter.New().Source(constant.SourceProcess),
	)
	assert.NoError(t, f)
	assert.Count(t, 1, workloads)
	assert.String(t, "echo", workloads[0].HostName)
}

func TestCollectKeepsFailingSourceWorkloads(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	collector_tester.AddProcess(v.Process, constant.FixtureService, true)
	_, e := v.Service.Collect(t.Context())
	assert.NoError(t, e)
	v.Process.Failure = errors.New("process list refused")
	outcomes, f := v.Service.Collect(t.Context())
	assert.NoError(t, f)
	assert.Error(t, outcomes[2].Error)
	workloads, g := v.Service.Workloads(
		t.Context(),
		workload_filter.New().Source(constant.SourceProcess),
	)
	assert.NoError(t, g)
	assert.Count(t, 1, workloads)
}

func TestCollectFailsWithoutInventory(t *testing.T) {
	v := service_tester.New(t)
	v.Netbox.Failure = errors.New("device list refused")
	_, e := v.Service.Collect(t.Context())
	assert.Error(t, e)
}

func TestCollectSightsLeases(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	collector_tester.AddLease(
		v.Lease,
		"delta",
		"198.51.100.8",
		"02:aa:bb:cc:dd:08",
		true,
	)
	outcomes, e := v.Service.Collect(t.Context())
	assert.NoError(t, e)
	last := outcomes[len(outcomes)-1]
	assert.String(t, "gopnsensed", last.Source)
	assert.True(t, last.Leases)
	assert.Integer(t, 1, last.Count)
	leases, f := v.Service.Leases(t.Context(), lease_filter.New().Host("delta"))
	assert.NoError(t, f)
	assert.Count(t, 1, leases)
}
