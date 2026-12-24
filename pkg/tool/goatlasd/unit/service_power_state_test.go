package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/power_state_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/service"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"strings"
	"testing"
	"time"
)

func TestPowerStateResolvesItsHost(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	_, e := v.Service.Collect(t.Context())
	assert.NoError(t, e)
	f := v.Service.Announce(
		t.Context(),
		"DELTA",
		constant.PowerStateAsleep,
		constant.FixturePowerStateStart,
	)
	assert.NoError(t, f)
	g := v.Service.Announce(
		t.Context(),
		"delta",
		constant.PowerStateAwake,
		constant.FixturePowerStateStart.Add(time.Hour),
	)
	assert.NoError(t, g)
	held, h := v.Service.PowerStates(t.Context())
	assert.NoError(t, h)
	assert.Count(t, 1, held)
	assert.String(t, "delta", held[0].HostName)
	assert.String(t, "dcim.device", held[0].HostKind)
	assert.String(t, "awake", held[0].State)
	assert.True(
		t,
		held[0].StartTime.Equal(constant.FixturePowerStateStart.Add(time.Hour)),
	)
}

func TestPowerStateLoadsInventoryBeforeAnyCollection(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	e := v.Service.Announce(
		t.Context(),
		constant.FixtureVirtualMachineNode,
		constant.PowerStateDarkWake,
		constant.FixturePowerStateStart,
	)
	assert.NoError(t, e)
	held, f := v.Service.PowerStates(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 1, held)
	assert.String(t, "dark_wake", held[0].State)
}

func TestPowerStateResolvesThroughLastCollectionWhileInventoryAway(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	_, e := v.Service.Collect(t.Context())
	assert.NoError(t, e)
	v.Netbox.Failure = outage_tester.RefusedDial()
	f := v.Service.Announce(
		t.Context(),
		"delta",
		constant.PowerStateAsleep,
		constant.FixturePowerStateStart,
	)
	assert.NoError(t, f)
}

func TestPowerStateRefusesHostOutsideInventory(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	e := v.Service.Announce(
		t.Context(),
		"zulu",
		constant.PowerStateAsleep,
		constant.FixturePowerStateStart,
	)
	assert.True(t, not_found.Is(e))
}

func TestPowerStateRefusesUnknownState(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	e := v.Service.Announce(
		t.Context(),
		"delta",
		"napping",
		constant.FixturePowerStateStart,
	)
	assert.True(t, validation.Is(e))
}

func TestPowerStateUnavailableWhileInventoryAway(t *testing.T) {
	v := service_tester.New(t)
	v.Netbox.Failure = outage_tester.RefusedDial()
	e := v.Service.Announce(
		t.Context(),
		"delta",
		constant.PowerStateAsleep,
		constant.FixturePowerStateStart,
	)
	assert.True(t, unavailable.Is(e))
}

func TestPowerStateSeriesHoldOneStateAndCountEachAnnouncement(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()

	for _, s := range []string{
		constant.PowerStateAsleep,
		constant.PowerStateDarkWake,
		constant.PowerStateAsleep,
	} {
		assert.NoError(
			t,
			v.Service.Announce(
				t.Context(),
				"delta",
				s,
				constant.FixturePowerStateStart,
			),
		)
	}

	expected := `
# HELP atlas_power_state The power state a host last announced, 1 for the state it holds
# TYPE atlas_power_state gauge
atlas_power_state{host="delta",state="asleep"} 1
atlas_power_state{host="delta",state="awake"} 0
atlas_power_state{host="delta",state="dark_wake"} 0
# HELP atlas_power_state_announcements_total Power state announcements a host made, by the state announced
# TYPE atlas_power_state_announcements_total counter
atlas_power_state_announcements_total{host="delta",state="asleep"} 2
atlas_power_state_announcements_total{host="delta",state="dark_wake"} 1
`
	assert.NoError(
		t,
		testutil.GatherAndCompare(
			v.Registry,
			strings.NewReader(expected),
			constant.PowerStateMetric,
			"atlas_power_state_announcements_total",
		),
	)
}

func TestPowerStateSeriesSurviveRestart(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	assert.NoError(
		t,
		v.Service.Announce(
			t.Context(),
			"delta",
			constant.PowerStateAsleep,
			constant.FixturePowerStateStart,
		),
	)
	y := prometheus.NewRegistry()
	restarted := service.New(v.Store, v.Netbox, nil, nil, nil, 0, metric.New(y))
	c := power_state_collector.New(restarted.PowerStates)
	y.MustRegister(c)
	c.Start(t.Context())
	t.Cleanup(c.Close)
	expected := `
# HELP atlas_power_state The power state a host last announced, 1 for the state it holds
# TYPE atlas_power_state gauge
atlas_power_state{host="delta",state="asleep"} 1
atlas_power_state{host="delta",state="awake"} 0
atlas_power_state{host="delta",state="dark_wake"} 0
`
	assert.NoError(
		t,
		testutil.GatherAndCompare(
			y,
			strings.NewReader(expected),
			constant.PowerStateMetric,
		),
	)
}
