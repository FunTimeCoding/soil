package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/process_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/collector_tester"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/host_index_tester"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/peer_tester"
	"testing"
)

func TestProcessCollectsOnlyRunningEntries(t *testing.T) {
	f := collector_tester.New(t).ProcessClient()
	collector_tester.AddProcess(f, "gosublimed", true)
	collector_tester.AddProcess(f, "goflightd", false)
	collector_tester.AddProcess(f, "goqueryd", true)
	v, e := process_collector.New(f, peer_tester.NewGuard(t, f), "delta").Collect(
		context.Background(),
		host_index_tester.NewIndex(),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, v)
	assert.String(t, "gosublimed", v[0].Name)
	assert.String(t, "goqueryd", v[1].Name)
}

func TestProcessCollectsOnConfiguredMachine(t *testing.T) {
	f := collector_tester.New(t).ProcessClient()
	collector_tester.AddProcess(f, "gosublimed", true)
	v, e := process_collector.New(
		f,
		peer_tester.NewGuard(t, f),
		constant.FixtureVirtualMachineNode,
	).Collect(context.Background(), host_index_tester.NewIndex())
	assert.FatalOnError(t, e)
	assert.String(t, "echo", v[0].HostName)
	assert.String(t, "virtualization.virtualmachine", v[0].HostKind)
	assert.String(t, "goprocessd", v[0].Source)
}

func TestProcessRefusesUnknownMachine(t *testing.T) {
	f := collector_tester.New(t).ProcessClient()
	collector_tester.AddProcess(f, "gosublimed", true)
	_, e := process_collector.New(f, peer_tester.NewGuard(t, f), "nowhere").Collect(
		context.Background(),
		host_index_tester.NewIndex(),
	)
	assert.Error(t, e)
}

func TestProcessCarriesNoScope(t *testing.T) {
	f := collector_tester.New(t).ProcessClient()
	collector_tester.AddProcess(f, "gosublimed", true)
	v, e := process_collector.New(f, peer_tester.NewGuard(t, f), "delta").Collect(
		context.Background(),
		host_index_tester.NewIndex(),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "", v[0].Scope)
}
