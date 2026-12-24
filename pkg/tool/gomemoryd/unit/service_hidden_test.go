package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/service_tester"
	"testing"
)

func TestDashboardViewCountsOnlyVisibleMemories(t *testing.T) {
	o := service_tester.New(t, service_tester.WithHiddenTag("private"))
	alfa := o.CreateTagged("alfa", "shared")
	bravo := o.CreateTagged("bravo", "shared", "private")
	charlie := o.CreateTagged("charlie")
	assert.NoError(
		t,
		o.Service().CreateRelation(
			t.Context(),
			alfa.Identifier,
			bravo.Identifier,
			"",
		),
	)
	assert.NoError(
		t,
		o.Service().CreateRelation(
			t.Context(),
			alfa.Identifier,
			charlie.Identifier,
			"",
		),
	)
	v, e := o.Service().DashboardView(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 2, v.Active)
	assert.Integer(t, 2, v.Types["feedback"])
	assert.Count(t, 1, v.Tags)
	assert.String(t, "shared", v.Tags[0].Tag)
	assert.Integer(t, 1, v.Tags[0].Count)
	assert.Integer(t, 1, v.Relations)
	assert.Integer(t, 1, v.Untyped)
	assert.Count(t, 2, v.Versions)

	for _, version := range v.Versions {
		assert.True(t, version.Name != "bravo")
	}
}

func TestMemoryListLeavesHiddenMemoriesOut(t *testing.T) {
	o := service_tester.New(t, service_tester.WithHiddenTag("private"))
	o.CreateTagged("alfa")
	o.CreateTagged("bravo", "private")
	l, e := o.Service().MemoryList(t.Context(), "", "", "", 1)
	assert.NoError(t, e)
	assert.Integer(t, 1, l.Total)
	assert.Count(t, 1, l.Memories)
	assert.String(t, "alfa", l.Memories[0].Name)
}

func TestHiddenMemoryViewReadsAsNotFound(t *testing.T) {
	o := service_tester.New(t, service_tester.WithHiddenTag("private"))
	bravo := o.CreateTagged("bravo", "private")
	_, e := o.Service().MemoryView(t.Context(), bravo.Identifier)
	assert.True(t, not_found.Is(e))
}

func TestMemoryViewLeavesHiddenRelatedOut(t *testing.T) {
	o := service_tester.New(t, service_tester.WithHiddenTag("private"))
	alfa := o.CreateTagged("alfa")
	bravo := o.CreateTagged("bravo", "private")
	charlie := o.CreateTagged("charlie")
	assert.NoError(
		t,
		o.Service().CreateRelation(
			t.Context(),
			alfa.Identifier,
			bravo.Identifier,
			"",
		),
	)
	assert.NoError(
		t,
		o.Service().CreateRelation(
			t.Context(),
			alfa.Identifier,
			charlie.Identifier,
			"",
		),
	)
	v, e := o.Service().MemoryView(t.Context(), alfa.Identifier)
	assert.NoError(t, e)
	assert.Count(t, 1, v.Related)
	assert.String(t, "charlie", v.Related[0].Name)
}

func TestVisibleRelationsLeaveHiddenEndpointsOut(t *testing.T) {
	o := service_tester.New(t, service_tester.WithHiddenTag("private"))
	alfa := o.CreateTagged("alfa")
	bravo := o.CreateTagged("bravo", "private")
	charlie := o.CreateTagged("charlie")
	assert.NoError(
		t,
		o.Service().CreateRelation(
			t.Context(),
			bravo.Identifier,
			alfa.Identifier,
			"",
		),
	)
	assert.NoError(
		t,
		o.Service().CreateRelation(
			t.Context(),
			alfa.Identifier,
			charlie.Identifier,
			"",
		),
	)
	relations, e := o.Service().VisibleRelations(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, relations)
	assert.String(t, "charlie", relations[0].TargetName)
}
