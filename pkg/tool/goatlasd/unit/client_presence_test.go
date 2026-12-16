package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestClientAnnouncesAndReadsPresence(t *testing.T) {
	s := base.New(t)
	s.SeedInventory()
	c := client_tester.New(t, s, generativeConstant.ModelContextTestToken)
	e := c.AnnouncePresence(
		t.Context(),
		"delta",
		constant.PresenceAsleep,
		constant.FixturePresenceStart,
	)
	assert.FatalOnError(t, e)
	held, f := c.ListPresences(t.Context())
	assert.FatalOnError(t, f)
	assert.Count(t, 1, held)
	assert.String(t, "delta", held[0].PlaceName)
	assert.String(t, "asleep", held[0].State)
	assert.True(t, held[0].Since.Equal(constant.FixturePresenceStart))
}

func TestClientReadsPresenceRefusalsByClass(t *testing.T) {
	s := base.New(t)
	s.SeedInventory()
	c := client_tester.New(t, s, generativeConstant.ModelContextTestToken)
	unknown := c.AnnouncePresence(
		t.Context(),
		"zulu",
		constant.PresenceAsleep,
		constant.FixturePresenceStart,
	)
	assert.True(t, not_found.Is(unknown))
	napping := c.AnnouncePresence(
		t.Context(),
		"delta",
		"napping",
		constant.FixturePresenceStart,
	)
	assert.True(t, validation.Is(napping))
}

func TestClientReadsPresenceUnavailableWhileInventoryAway(t *testing.T) {
	s := base.New(t)
	s.Netbox.Failure = outage_tester.RefusedDial()
	c := client_tester.New(t, s, generativeConstant.ModelContextTestToken)
	e := c.AnnouncePresence(
		t.Context(),
		"delta",
		constant.PresenceAsleep,
		constant.FixturePresenceStart,
	)
	assert.True(t, unavailable.Is(e))
}
