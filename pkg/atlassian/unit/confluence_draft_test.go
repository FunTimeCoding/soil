package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/unit/atlassian_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestCreateDraftPostsDraftUnderParent(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"id":"9","title":"Alfa","status":"draft"}`),
	)
	p, e := atlassian_tester.New(t).ConfluenceClient(s.URL).CreateDraftPage(
		t.Context(),
		"1",
		"5",
		"Alfa",
		"bravo",
	)
	assert.NoError(t, e)
	assert.String(t, "9", p.Identifier)
	assert.String(t, http.MethodPost, s.Last().Method)
	assert.String(t, "/wiki/api/v2/pages", s.Last().URL.Path)
	sent := s.BodyObject(0)
	assert.Any(t, "1", sent["spaceId"])
	assert.Any(t, "5", sent["parentId"])
	assert.Any(t, "Alfa", sent[constant.ConfluenceTitle])
	assert.Any(t, "draft", sent[constant.ConfluenceStatus])
}

func TestUpdatePageSendsNextVersion(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			`{"id":"9","title":"Alfa","version":{"number":4}}`,
			`{"id":"9","title":"Alfa","version":{"number":5}}`,
		),
	)
	_, e := atlassian_tester.New(t).ConfluenceClient(s.URL).UpdatePage(
		t.Context(),
		"9",
		"Alfa",
		"charlie",
		"delta",
	)
	assert.NoError(t, e)
	assert.String(t, http.MethodGet, s.Request(0).Method)
	assert.String(t, http.MethodPut, s.Last().Method)
	assert.String(t, "/wiki/api/v2/pages/9", s.Last().URL.Path)
	sent := s.LastBody()
	assert.StringContains(t, `"number":5`, sent)
	assert.StringContains(t, `"message":"delta"`, sent)
	assert.StringContains(t, `"status":"current"`, sent)
}

func TestDraftOverlayAsksForDraft(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"id":"9","title":"Alfa"}`),
	)
	_, e := atlassian_tester.New(t).ConfluenceClient(s.URL).DraftOverlay(
		t.Context(),
		"9",
	)
	assert.NoError(t, e)
	assert.String(t, "/wiki/api/v2/pages/9", s.Last().URL.Path)
	assert.String(
		t,
		"true",
		s.Last().URL.Query().Get(constant.ConfluenceGetDraft),
	)
}

func TestDeleteDraftMarksDraft(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent),
	)
	assert.NoError(
		t,
		atlassian_tester.New(t).ConfluenceClient(s.URL).DeleteDraft(
			t.Context(),
			"9",
		),
	)
	assert.String(t, http.MethodDelete, s.Last().Method)
	assert.String(t, "/wiki/api/v2/pages/9", s.Last().URL.Path)
	assert.String(
		t,
		"true",
		s.Last().URL.Query().Get(constant.ConfluenceDraftParameter),
	)
}

func TestDraftPagesFollowNextPage(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			`{"results":[{"id":"9","title":"Alfa"}],"_links":{"next":"/wiki/rest/api/content?cursor=echo"}}`,
			`{"results":[{"id":"10","title":"Bravo"}],"_links":{}}`,
		),
	)
	pages, e := atlassian_tester.New(t).ConfluenceClient(s.URL).DraftPages(
		t.Context(),
	)
	assert.NoError(t, e)
	assert.Count(t, 2, pages)
	assert.String(t, "/wiki/rest/api/content", s.Request(0).URL.Path)
	assert.String(
		t,
		"draft",
		s.Request(0).URL.Query().Get(constant.ConfluenceStatus),
	)
	assert.String(t, "echo", s.Last().URL.Query().Get("cursor"))
}

func TestSearchAsksOldInterface(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"results":[]}`),
	)
	_, e := atlassian_tester.New(t).ConfluenceClient(s.URL).Search(
		t.Context(),
		"title = %s",
		"Alfa",
	)
	assert.NoError(t, e)
	assert.String(t, "/wiki/rest/api/content/search", s.Last().URL.Path)
	assert.String(
		t,
		"title = Alfa",
		s.Last().URL.Query().Get(constant.ConfluenceQuery),
	)
}
