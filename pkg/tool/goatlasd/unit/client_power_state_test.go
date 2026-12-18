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

func TestClientAnnouncesAndReadsPowerState(t *testing.T) {
	s := base.New(t)
	s.SeedInventory()
	c := client_tester.New(t, s, generativeConstant.ModelContextTestToken)
	e := c.AnnouncePowerState(
		t.Context(),
		"delta",
		constant.PowerStateAsleep,
		constant.FixturePowerStateStart,
	)
	assert.FatalOnError(t, e)
	held, f := c.ListPowerStates(t.Context())
	assert.FatalOnError(t, f)
	assert.Count(t, 1, held)
	assert.String(t, "delta", held[0].HostName)
	assert.String(t, "asleep", held[0].State)
	assert.True(t, held[0].Since.Equal(constant.FixturePowerStateStart))
}

func TestClientReadsPowerStateRefusalsByClass(t *testing.T) {
	s := base.New(t)
	s.SeedInventory()
	c := client_tester.New(t, s, generativeConstant.ModelContextTestToken)
	unknown := c.AnnouncePowerState(
		t.Context(),
		"zulu",
		constant.PowerStateAsleep,
		constant.FixturePowerStateStart,
	)
	assert.True(t, not_found.Is(unknown))
	napping := c.AnnouncePowerState(
		t.Context(),
		"delta",
		"napping",
		constant.FixturePowerStateStart,
	)
	assert.True(t, validation.Is(napping))
}

func TestClientReadsPowerStateUnavailableWhileInventoryAway(t *testing.T) {
	s := base.New(t)
	s.Netbox.Failure = outage_tester.RefusedDial()
	c := client_tester.New(t, s, generativeConstant.ModelContextTestToken)
	e := c.AnnouncePowerState(
		t.Context(),
		"delta",
		constant.PowerStateAsleep,
		constant.FixturePowerStateStart,
	)
	assert.True(t, unavailable.Is(e))
}
