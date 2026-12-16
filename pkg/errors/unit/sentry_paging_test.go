package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/unit/page_server"
	"github.com/funtimecoding/soil/pkg/errors/unit/sentry_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestIssuesFollowsCursorToLastPage(t *testing.T) {
	s := page_server.New(
		t,
		`[{"id":"7","project":{"name":"alfa"}}]`,
		`[{"id":"8","project":{"name":"alfa"}}]`,
	)
	issues, e := sentry_tester.New(t).Client(s.URL).Issues(
		t.Context(),
		"alfa",
		"1",
		constant.PeriodFortnight,
	)
	assert.FatalOnError(t, e)
	var identifiers []string

	for _, i := range issues {
		identifiers = append(identifiers, i.Raw.Identifier)
	}

	assert.Strings(t, []string{"7", "8"}, identifiers)
	assert.Strings(t, []string{"", "0:1:0"}, s.Cursors())
}

func TestOrganizationsFollowCursorToLastPage(t *testing.T) {
	s := page_server.New(
		t,
		`[{"slug":"alfa"}]`,
		`[{"slug":"bravo"}]`,
		`[{"slug":"charlie"}]`,
	)
	organizations, e := sentry_tester.New(t).Client(s.URL).Organizations(
		t.Context(),
	)
	assert.FatalOnError(t, e)
	var slugs []string

	for _, o := range organizations {
		slugs = append(slugs, o.Slug)
	}

	assert.Strings(t, []string{"alfa", "bravo", "charlie"}, slugs)
}

func TestSearchIssuesHandsOutNextCursor(t *testing.T) {
	s := page_server.New(t, `[{"id":"7"}]`, `[{"id":"8"}]`)
	c := sentry_tester.New(t).Client(s.URL)
	first, e := c.SearchIssues(t.Context(), "alfa", "", "", 0, "")
	assert.FatalOnError(t, e)
	assert.String(t, "7", first.Items[0].Identifier)
	assert.String(t, "0:1:0", first.Next)
	second, f := c.SearchIssues(t.Context(), "alfa", "", "", 0, first.Next)
	assert.FatalOnError(t, f)
	assert.String(t, "8", second.Items[0].Identifier)
	assert.String(t, "", second.Next)
	assert.Strings(t, []string{"", "0:1:0"}, s.Cursors())
}

func TestSearchEventsReadsRowsFromEnvelope(t *testing.T) {
	s := page_server.New(
		t,
		`{"data":[{"id":"alfa"}]}`,
		`{"data":[{"id":"bravo"}]}`,
	)
	c := sentry_tester.New(t).Client(s.URL)
	first, e := c.SearchEvents(t.Context(), "alfa", "", "", 0, "")
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", first.Items[0].Identifier)
	second, f := c.SearchEvents(t.Context(), "alfa", "", "", 0, first.Next)
	assert.FatalOnError(t, f)
	assert.String(t, "bravo", second.Items[0].Identifier)
	assert.String(t, "", second.Next)
}

func TestCursorThatDoesNotAdvanceIsUnexpected(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`[{"slug":"alfa"}]`),
		upstream_server.WithHeader(
			http.Header{
				webConstant.LinkHeader: {
					`<https://sentry.example/api/0/organizations/?&cursor=0:1:0>; rel="next"; results="true"`,
				},
			},
		),
	)
	_, e := sentry_tester.New(t).Client(s.URL).Organizations(t.Context())
	assert.True(t, unexpected.Is(e))
	assert.StringContains(t, "cursor did not advance", e.Error())
	assert.Integer(t, 2, s.Count())
}

func TestListAnswerWithoutLinkIsUnexpected(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`[{"slug":"alfa"}]`))
	_, e := sentry_tester.New(t).Client(s.URL).Organizations(t.Context())
	assert.True(t, unexpected.Is(e))
	assert.StringContains(t, "no Link header", e.Error())
}
