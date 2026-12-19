package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/service_tester"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"strings"
	"testing"
	"time"
)

func TestDependencyRestsWhereItsHostIsAwayOrNotActive(t *testing.T) {
	v := service_tester.New(t)
	v.SeedDependencyInventory()
	v.WithDependencies(
		t.Context(),
		map[string][]string{
			"host.example": {"198.51.100.8"},
			"cluster.test": {"10.0.0.1"},
		},
		dependency.New("alfa", "papa", "198.51.100.8"),
		dependency.New("alfa", "quebec", "198.51.100.9"),
		dependency.New("bravo", "romeo", "203.0.113.7"),
		dependency.New("bravo", "named", "host.example"),
		dependency.New("charlie", "cluster", "cluster.test"),
	)
	_, e := v.Service.Collect(t.Context())
	assert.FatalOnError(t, e)
	assert.FatalOnError(
		t,
		v.Service.Announce(
			t.Context(),
			constant.FixtureDeviceNode,
			constant.PowerStateAsleep,
			constant.FixturePowerStateStart,
		),
	)
	assert.Count(t, 0, v.Service.Rest(t.Context()))
	assert.FatalOnError(
		t,
		testutil.GatherAndCompare(
			v.Registry,
			strings.NewReader(
				`
# HELP atlas_peer_resting 1 while the host a peer is dialed at is asleep or not active in NetBox, so its absence is expected
# TYPE atlas_peer_resting gauge
atlas_peer_resting{host="delta",job="alfa",peer="papa"} 0
atlas_peer_resting{host="foxtrot",job="alfa",peer="quebec"} 1
atlas_peer_resting{host="golf",job="bravo",peer="romeo"} 1
atlas_peer_resting{host="delta",job="bravo",peer="named"} 0
atlas_peer_resting{host="",job="charlie",peer="cluster"} 0
`,
			),
			constant.RestingMetric,
		),
	)
}

func TestDependencyNamesHostItResolvedTo(t *testing.T) {
	v := service_tester.New(t)
	v.SeedDependencyInventory()
	v.WithDependencies(
		t.Context(),
		map[string][]string{"host.example": {"198.51.100.8"}},
		dependency.New("alfa", "romeo", "203.0.113.7"),
		dependency.New("alfa", "named", "host.example"),
		dependency.New("alfa", "lost", "lost.example"),
	)
	_, e := v.Service.Collect(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 0, v.Service.Rest(t.Context()))
	d, f := v.Service.Dependencies(dependency_filter.New())
	assert.FatalOnError(t, f)
	assert.Count(t, 3, d)
	assert.String(t, "lost", d[0].Peer)
	assert.String(t, "", d[0].HostName)
	assert.False(t, d[0].Resting)
	assert.String(t, "delta", d[1].HostName)
	assert.String(t, "golf", d[2].HostName)
	assert.String(t, "dcim.device", d[2].HostKind)
}

func TestDependencyOutlivesItsReport(t *testing.T) {
	v := service_tester.New(t)
	v.SeedDependencyInventory()
	s := v.WithDependencies(
		t.Context(),
		map[string][]string{},
		dependency.New("alfa", "romeo", "203.0.113.7"),
	)
	_, e := v.Service.Collect(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 0, v.Service.Rest(t.Context()))
	s.List = nil
	assert.FatalOnError(
		t,
		v.Service.Announce(
			t.Context(),
			constant.FixtureDeviceNode,
			constant.PowerStateAsleep,
			constant.FixturePowerStateStart,
		),
	)
	assert.Count(t, 0, v.Service.Rest(t.Context()))
	d, f := v.Service.Dependencies(dependency_filter.New())
	assert.FatalOnError(t, f)
	assert.Count(t, 1, d)
	assert.True(t, d[0].Resting)
}

func TestDependencySweptPastRetention(t *testing.T) {
	v := service_tester.New(t)
	v.SeedDependencyInventory()
	s := v.WithDependencies(
		t.Context(),
		map[string][]string{},
		dependency.New("alfa", "romeo", "203.0.113.7"),
	)
	_, e := v.Service.Collect(t.Context())
	assert.FatalOnError(t, e)
	stale := dependency.New("bravo", "sierra", "203.0.113.7")
	stale.SeenAt = time.Now().Add(-2 * constant.FixtureRetention)
	assert.FatalOnError(t, v.Store.SaveDependency(stale))
	s.List = nil
	assert.Count(t, 0, v.Service.Rest(t.Context()))
	d, f := v.Service.Dependencies(dependency_filter.New())
	assert.FatalOnError(t, f)
	assert.Count(t, 0, d)
}

func TestDependencyRestoredAtStart(t *testing.T) {
	v := service_tester.New(t)
	stored := dependency.New("alfa", "romeo", "203.0.113.7")
	stored.Resting = true
	stored.HostName = constant.FixtureDeviceNode
	stored.SeenAt = time.Now()
	assert.FatalOnError(t, v.Store.SaveDependency(stored))
	assert.FatalOnError(t, v.Service.RestoreDependencies())
	assert.FatalOnError(
		t,
		testutil.GatherAndCompare(
			v.Registry,
			strings.NewReader(
				`
# HELP atlas_peer_resting 1 while the host a peer is dialed at is asleep or not active in NetBox, so its absence is expected
# TYPE atlas_peer_resting gauge
atlas_peer_resting{host="golf",job="alfa",peer="romeo"} 1
`,
			),
			constant.RestingMetric,
		),
	)
}
