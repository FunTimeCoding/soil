package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/space"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/unit/atlassian_tester"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestSpaceMissingFromListIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			`{"results":[{"id":"1","name":"Alfa"}],"_links":{}}`,
		),
	)
	_, e := atlassian_tester.New(t).ConfluenceClient(s.URL).Space(
		t.Context(),
		"Bravo",
	)
	assert.True(t, not_found.Is(e))
}

func TestPageMissingFromSpaceIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			`{"results":[{"id":"1","name":"Alfa"}],"_links":{}}`,
			`{"results":[],"_links":{}}`,
		),
	)
	_, e := atlassian_tester.New(t).ConfluenceClient(s.URL).SpacePage(
		t.Context(),
		"Alfa",
		"Bravo",
	)
	assert.True(t, not_found.Is(e))
	assert.Integer(t, 2, s.Count())
	q := s.Last().URL.Query()
	assert.String(t, "1", q.Get(constant.ConfluenceSpaceIdentifier))
	assert.String(t, "Bravo", q.Get(constant.ConfluenceTitle))
}

func TestPageHeldTwiceInSpaceIsAmbiguous(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			`{"results":[{"id":"1","name":"Alfa"}],"_links":{}}`,
			`{"results":[{"id":"5","title":"Bravo"},{"id":"6","title":"Bravo"}],"_links":{}}`,
		),
	)
	_, e := atlassian_tester.New(t).ConfluenceClient(s.URL).SpacePage(
		t.Context(),
		"Alfa",
		"Bravo",
	)
	assert.True(t, ambiguous.Is(e))
}

func TestSpacesFollowNextPage(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(
			`{"results":[{"id":"1","name":"Bravo"}],"_links":{"next":"/wiki/api/v2/spaces?cursor=charlie"}}`,
			`{"results":[{"id":"2","name":"Alfa"}],"_links":{}}`,
		),
	)
	spaces, e := atlassian_tester.New(t).ConfluenceClient(s.URL).Spaces(
		t.Context(),
	)
	assert.NoError(t, e)
	assert.Strings(t, []string{"Alfa", "Bravo"}, space.Names(spaces))
	assert.String(t, "charlie", s.Last().URL.Query().Get("cursor"))
}
