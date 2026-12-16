package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/service"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"strings"
	"testing"
	"time"
)

func TestPresenceResolvesItsPlace(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	_, e := v.Service.Collect(t.Context())
	assert.FatalOnError(t, e)
	f := v.Service.Announce(
		t.Context(),
		"DELTA",
		constant.PresenceAsleep,
		constant.FixturePresenceStart,
	)
	assert.FatalOnError(t, f)
	g := v.Service.Announce(
		t.Context(),
		"delta",
		constant.PresenceAwake,
		constant.FixturePresenceStart.Add(time.Hour),
	)
	assert.FatalOnError(t, g)
	held, h := v.Service.Presences()
	assert.FatalOnError(t, h)
	assert.Count(t, 1, held)
	assert.String(t, "delta", held[0].PlaceName)
	assert.String(t, "dcim.device", held[0].PlaceKind)
	assert.String(t, "awake", held[0].State)
	assert.True(
		t,
		held[0].Since.Equal(constant.FixturePresenceStart.Add(time.Hour)),
	)
}

func TestPresenceLoadsInventoryBeforeAnyCollection(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	e := v.Service.Announce(
		t.Context(),
		constant.FixtureVirtualMachineNode,
		constant.PresenceDarkWake,
		constant.FixturePresenceStart,
	)
	assert.FatalOnError(t, e)
	held, f := v.Service.Presences()
	assert.FatalOnError(t, f)
	assert.Count(t, 1, held)
	assert.String(t, "dark_wake", held[0].State)
}

func TestPresenceResolvesThroughLastCollectionWhileInventoryAway(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	_, e := v.Service.Collect(t.Context())
	assert.FatalOnError(t, e)
	v.Netbox.Failure = outage_tester.RefusedDial()
	f := v.Service.Announce(
		t.Context(),
		"delta",
		constant.PresenceAsleep,
		constant.FixturePresenceStart,
	)
	assert.FatalOnError(t, f)
}

func TestPresenceRefusesPlaceOutsideInventory(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	e := v.Service.Announce(
		t.Context(),
		"zulu",
		constant.PresenceAsleep,
		constant.FixturePresenceStart,
	)
	assert.True(t, not_found.Is(e))
}

func TestPresenceRefusesUnknownState(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	e := v.Service.Announce(
		t.Context(),
		"delta",
		"napping",
		constant.FixturePresenceStart,
	)
	assert.True(t, validation.Is(e))
}

func TestPresenceUnavailableWhileInventoryAway(t *testing.T) {
	v := service_tester.New(t)
	v.Netbox.Failure = outage_tester.RefusedDial()
	e := v.Service.Announce(
		t.Context(),
		"delta",
		constant.PresenceAsleep,
		constant.FixturePresenceStart,
	)
	assert.True(t, unavailable.Is(e))
}

func TestPresenceSeriesHoldOneStateAndCountEachAnnouncement(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()

	for _, s := range []string{
		constant.PresenceAsleep,
		constant.PresenceDarkWake,
		constant.PresenceAsleep,
	} {
		assert.FatalOnError(
			t,
			v.Service.Announce(
				t.Context(),
				"delta",
				s,
				constant.FixturePresenceStart,
			),
		)
	}

	expected := `
# HELP atlas_presence The presence a place last announced, 1 for the state it holds
# TYPE atlas_presence gauge
atlas_presence{place="delta",state="asleep"} 1
atlas_presence{place="delta",state="awake"} 0
atlas_presence{place="delta",state="dark_wake"} 0
# HELP atlas_presence_announcements_total Presence announcements a place made, by the state announced
# TYPE atlas_presence_announcements_total counter
atlas_presence_announcements_total{place="delta",state="asleep"} 2
atlas_presence_announcements_total{place="delta",state="dark_wake"} 1
`
	assert.FatalOnError(
		t,
		testutil.GatherAndCompare(
			v.Registry,
			strings.NewReader(expected),
			"atlas_presence",
			"atlas_presence_announcements_total",
		),
	)
}

func TestPresenceSeriesSurviveRestart(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	assert.FatalOnError(
		t,
		v.Service.Announce(
			t.Context(),
			"delta",
			constant.PresenceAsleep,
			constant.FixturePresenceStart,
		),
	)
	y := prometheus.NewRegistry()
	restarted := service.New(v.Store, v.Netbox, nil, nil, nil, 0, metric.New(y))
	assert.FatalOnError(t, restarted.RestorePresences())
	expected := `
# HELP atlas_presence The presence a place last announced, 1 for the state it holds
# TYPE atlas_presence gauge
atlas_presence{place="delta",state="asleep"} 1
atlas_presence{place="delta",state="awake"} 0
atlas_presence{place="delta",state="dark_wake"} 0
`
	assert.FatalOnError(
		t,
		testutil.GatherAndCompare(
			y,
			strings.NewReader(expected),
			"atlas_presence",
		),
	)
}
