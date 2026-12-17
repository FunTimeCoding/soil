package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/base"
	"slices"
	"testing"
)

func TestModelContextServesReadTools(t *testing.T) {
	s := base.New(t)
	s.Served().VerifyModelContext(t)
	names := s.Tools().ToolNames()
	slices.Sort(names)
	assert.Strings(
		t,
		[]string{
			"list_dependencies",
			"list_placements",
			"list_places",
			"list_presences",
			"list_sightings",
		},
		names,
	)
}

func TestModelContextListsDependenciesAtPlace(t *testing.T) {
	s := base.New(t)
	s.SeedDependencyInventory()
	s.WithDependencies(
		t.Context(),
		map[string][]string{},
		dependency.New("alfa", "romeo", "203.0.113.7"),
		dependency.New("alfa", "papa", "198.51.100.8"),
	)
	_, e := s.Service.Collect(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 0, s.Service.Rest(t.Context()))
	var v []server.Dependency
	assert.FatalOnError(
		t,
		notation.Decode(
			s.Tools().MustCallTool(
				constant.ListDependencies,
				map[string]any{
					constant.PlaceArgument: constant.FixtureDeviceNode,
				},
			),
			&v,
		),
	)
	assert.Count(t, 1, v)
	assert.String(t, "romeo", v[0].Peer)
	assert.String(t, "golf", *v[0].PlaceName)
}
