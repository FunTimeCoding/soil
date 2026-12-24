package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/window_tester"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"testing"
)

func TestRelationStampRunsOnServiceClock(t *testing.T) {
	s := base.New(t, service_tester.WithClock(window_tester.Now))
	c := s.MemoryClient()
	target, e := c.PostMemory(
		t.Context(),
		client.PostMemoryJSONRequestBody{
			Name:        "clocked target",
			Content:     "clocked target content",
			Description: "clocked target memory",
			Type:        new("feedback"),
		},
	)
	assert.NoError(t, e)
	assert.NoError(
		t,
		c.PostRelation(
			t.Context(),
			client.PostRelationJSONRequestBody{
				SourceIdentifier: s.ClockedMemory(),
				TargetIdentifier: target.Identifier,
			},
		),
	)
	relations, f := s.Store().ListRelations(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 1, relations)
	assert.String(t, "2026-08-16T20:00:00Z", relations[0].CreateTime)
}

func TestMemoryCreateStampRunsOnServiceClock(t *testing.T) {
	s := base.New(t, service_tester.WithClock(window_tester.Now))
	m, e := s.Store().GetMemory(t.Context(), s.ClockedMemory())
	assert.NoError(t, e)
	assert.String(t, "2026-08-16T20:00:00Z", m.CreateTime)
}

func TestMemoryUpdateStampRunsOnServiceClock(t *testing.T) {
	s := base.New(t, service_tester.WithClock(window_tester.Now))
	identifier := s.ClockedMemory()
	_, e := s.MemoryClient().PutMemory(
		t.Context(),
		identifier,
		client.PutMemoryJSONRequestBody{Content: new("changed content")},
	)
	assert.NoError(t, e)
	m, f := s.Store().GetMemory(t.Context(), identifier)
	assert.NoError(t, f)
	assert.String(t, "2026-08-16T20:00:00Z", m.UpdateTime)
}

func TestMemoryForgetStampRunsOnServiceClock(t *testing.T) {
	s := base.New(t, service_tester.WithClock(window_tester.Now))
	identifier := s.ClockedMemory()
	_, e := s.MemoryClient().DeleteMemory(
		t.Context(),
		identifier,
		&client.DeleteMemoryParams{},
	)
	assert.NoError(t, e)
	m, f := s.Store().GetMemory(t.Context(), identifier)
	assert.NoError(t, f)
	assert.False(t, m.IsActive)
	assert.String(t, "2026-08-16T20:00:00Z", m.UpdateTime)
}

func TestImpressionArrivalStampRunsOnServiceClock(t *testing.T) {
	s := base.New(t, service_tester.WithClock(window_tester.Now))
	c, e := client.NewClientWithResponses(
		s.ContextServer.Address(webConstant.RootPath),
		client.WithHTTPClient(s.ContextServer.Client()),
		client.WithRequestEditorFn(
			web.BearerEditor(generativeConstant.ModelContextTestToken),
		),
	)
	assert.NoError(t, e)
	_, f := c.PostImpressionsWithResponse(
		t.Context(),
		client.PostImpressionsJSONRequestBody{Content: "arrived impression"},
	)
	assert.NoError(t, f)
	impressions, g := s.Store().RecentImpressions(t.Context(), "")
	assert.NoError(t, g)
	assert.Count(t, 1, impressions)
	assert.String(t, "2026-08-16T20:00:00Z", impressions[0].CreateTime)
}
