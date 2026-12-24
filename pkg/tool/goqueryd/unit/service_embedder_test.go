package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/search_option"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestPushIsEmbeddedWhileEmbedderAnswers(t *testing.T) {
	q := service_tester.New(t)
	assert.String(
		t,
		"",
		q.PushDocument(
			t.Context(),
			"notes",
			"alfa.md",
			"# Alfa\n\nzulu.\n",
			nil,
		),
	)
	assert.Integer(t, 0, q.Status().PendingEmbeddings)
}

func TestPushWhileEmbedderIsDownIsStoredWithItsMetadata(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.Fail(outage_tester.RefusedDial())
	v := q.Service()
	warning := q.PushDocument(
		t.Context(),
		"notes",
		"alfa.md",
		"# Alfa\n\nzulu.\n",
		map[string][]string{"scope": {"alfa"}},
	)
	assert.StringContains(t, "stored; embedding pending", warning)
	assert.StringContains(t, "embedder unreachable since", warning)
	assert.Integer(t, 1, q.Status().PendingEmbeddings)
	listed, e := v.ListDocuments(
		t.Context(),
		"notes",
		map[string]string{"scope": "alfa"},
		0,
		0,
		false,
	)
	assert.NoError(t, e)
	assert.Count(t, 1, listed.Results)
}

func TestHybridSearchFailsAtOnceWhileEmbedderIsDown(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.Fail(outage_tester.RefusedDial())
	v := q.Service()
	_, e := v.Search(t.Context(), search_option.New("zulu", 10))
	assert.True(t, unavailable.Is(e))
	_, f := v.Search(t.Context(), search_option.New("zulu", 10))
	assert.True(t, unavailable.Is(f))
	assert.StringContains(t, "embedder unreachable since", f.Error())
	assert.Integer(t, 1, m.Calls())
}

func TestKeywordSearchNeedsNoEmbedder(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.Fail(outage_tester.RefusedDial())
	v := q.Service()
	q.PushDocument(t.Context(), "notes", "alfa.md", "# Alfa\n\nzulu.\n", nil)
	o := search_option.New("zulu", 10)
	o.Mode = "keyword"
	found, e := v.Search(t.Context(), o)
	assert.NoError(t, e)
	assert.Count(t, 1, found.Results)
}

func TestPendingDocumentsWaitWhileEmbedderIsDown(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.Fail(outage_tester.RefusedDial())
	v := q.Service()
	q.PushDocument(t.Context(), "notes", "alfa.md", "# Alfa\n\nzulu.\n", nil)
	_, e := v.Embed(t.Context())
	assert.True(t, unavailable.Is(e))
	assert.Integer(t, 1, q.Status().PendingEmbeddings)
}
