package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/client_tester"
	"testing"
)

func TestClientListsDependenciesByHost(t *testing.T) {
	s := base.New(t)
	s.SeedDependencyInventory()
	s.WithDependencies(
		t.Context(),
		map[string][]string{},
		dependency.New("alfa", "romeo", "203.0.113.7"),
		dependency.New("alfa", "papa", "198.51.100.8"),
		dependency.New("bravo", "lost", "lost.example"),
	)
	_, e := s.Service.Collect(t.Context())
	assert.FatalOnError(t, e)
	assert.FatalOnError(
		t,
		s.Service.Announce(
			t.Context(),
			constant.FixtureDeviceNode,
			constant.PowerStateAsleep,
			constant.FixturePowerStateStart,
		),
	)
	assert.Count(t, 0, s.Service.Rest(t.Context()))
	c := client_tester.New(t, s, generativeConstant.ModelContextTestToken)
	all, f := c.ListDependencies(t.Context(), dependency_filter.New())
	assert.FatalOnError(t, f)
	assert.Count(t, 3, all)
	assert.String(t, "papa", all[0].Peer)
	assert.String(t, "delta", *all[0].HostName)
	assert.Nil(t, all[2].HostName)
	at, g := c.ListDependencies(
		t.Context(),
		dependency_filter.New().Host(constant.FixtureDeviceNode),
	)
	assert.FatalOnError(t, g)
	assert.Count(t, 1, at)
	assert.String(t, "romeo", at[0].Peer)
	assert.True(t, at[0].Resting)
}
