package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/chunk"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	"testing"
)

func TestRefusedChunkLeavesRestOfItsDocumentEmbedded(t *testing.T) {
	body := fixture.Read(systemConstant.LimitPath, "manual.txt")
	assert.Count(
		t,
		3,
		chunk.Document(body, "manual.txt", service_tester.New(t).Reranker),
	)
	q := service_tester.New(t)
	m := q.Embedder
	m.Refuse("SYNOPSIS")
	q.PushDocument(t.Context(), "manual", "manual.txt", body, nil)
	assert.Integer(t, 2, q.Status().TotalEmbeddings)
}

func TestRefusedDocumentDoesNotHoldBackPendingOnes(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.Refuse("Bravo archive header")
	v := q.Service()
	q.AddCollection("limit", fixture.Path(systemConstant.LimitPath), "**/*")
	_, e := v.IndexCollections(t.Context(), "limit")
	assert.NoError(t, e)
	assert.Integer(t, 2, q.Status().PendingEmbeddings)
	_, f := v.Embed(t.Context())
	assert.True(t, validation.Is(f))
	s := q.Status()
	assert.Integer(t, 0, s.PendingEmbeddings)
	assert.Integer(t, 1, s.FailedEmbeddings)
	assert.Integer(t, 3, s.TotalEmbeddings)
}

func TestChunkOverEmbedderWindowNeverReachesEmbedder(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	q.Counter.SetTokenLimit(300)
	v := q.Service()
	q.PushDocument(
		t.Context(),
		"manual",
		"manual.txt",
		fixture.Read(systemConstant.LimitPath, "manual.txt"),
		nil,
	)
	assert.Integer(t, 1, m.Calls())
	s := q.Status()
	assert.Integer(t, 1, s.TotalEmbeddings)
	assert.Integer(t, 2, s.FailedEmbeddings)
	failed, e := v.Failed(t.Context(), "")
	assert.NoError(t, e)
	assert.StringContains(t, "over the embedder's window", failed[0].Reason)
	assert.StringContains(t, "tokens against 300", failed[0].Reason)
}

func TestRecordedRefusalIsNotRetried(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.Refuse("Bravo archive header")
	v := q.Service()
	q.PushDocument(
		t.Context(),
		"dense",
		"dense.md",
		fixture.Read(systemConstant.LimitPath, "dense.md"),
		nil,
	)
	calls := m.Calls()
	_, e := v.Embed(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, calls, m.Calls())
	assert.Integer(t, 1, q.Status().FailedEmbeddings)
}

func TestRechunkLeavesRefusedDocumentAlone(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.Refuse("SYNOPSIS")
	v := q.Service()
	q.PushDocument(
		t.Context(),
		"manual",
		"manual.txt",
		fixture.Read(systemConstant.LimitPath, "manual.txt"),
		nil,
	)
	changed, e := v.Rechunk(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 0, changed)
	assert.Integer(t, 1, q.Status().FailedEmbeddings)
}

func TestFailedListsRefusedChunk(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.Refuse("SYNOPSIS")
	v := q.Service()
	q.PushDocument(
		t.Context(),
		"manual",
		"manual.txt",
		fixture.Read(systemConstant.LimitPath, "manual.txt"),
		nil,
	)
	failed, e := v.Failed(t.Context(), "")
	assert.NoError(t, e)
	assert.Count(t, 1, failed)
	assert.String(t, "manual", failed[0].Collection)
	assert.String(t, "manual.txt", failed[0].Path)
	assert.Integer(t, 0, failed[0].Index)
	assert.Integer(t, 1, failed[0].FirstLine)
	assert.Integer(t, 99, failed[0].LastLine)
	assert.StringContains(t, "context length", failed[0].Reason)
	other, f := v.Failed(t.Context(), "other")
	assert.NoError(t, f)
	assert.Count(t, 0, other)
}

func TestPruneRemovesOldVersionOfPushedDocument(t *testing.T) {
	q := service_tester.New(t)
	v := q.Service()
	q.PushDocument(t.Context(), "notes", "alfa.md", "# Alfa\n\nzulu.\n", nil)
	q.PushDocument(t.Context(), "notes", "alfa.md", "# Alfa\n\nyankee.\n", nil)
	assert.Integer(t, 1, q.Status().TotalEmbeddings)
	assert.Integer(t, 1, int(q.Prune()))
	assert.Integer(t, 0, int(q.Prune()))
	assert.Integer(t, 1, q.Status().TotalEmbeddings)
	found, _, e := v.GetDocument(t.Context(), "notes/alfa.md")
	assert.NoError(t, e)
	assert.StringContains(t, "yankee", found.Body)
}

func TestPruneKeepsContentOfRefusedDocument(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.Refuse("Bravo archive header")
	q.PushDocument(
		t.Context(),
		"dense",
		"dense.md",
		fixture.Read(systemConstant.LimitPath, "dense.md"),
		nil,
	)
	assert.Integer(t, 0, int(q.Prune()))
	assert.Integer(t, 1, q.Status().FailedEmbeddings)
}

func TestDeletingDocumentClearsItsFailures(t *testing.T) {
	q := service_tester.New(t)
	m := q.Embedder
	m.Refuse("SYNOPSIS")
	v := q.Service()
	q.PushDocument(
		t.Context(),
		"manual",
		"manual.txt",
		fixture.Read(systemConstant.LimitPath, "manual.txt"),
		nil,
	)
	assert.Integer(t, 1, q.Status().FailedEmbeddings)
	deleted, e := v.DeleteDocument(t.Context(), "manual", "manual.txt")
	assert.NoError(t, e)
	assert.True(t, deleted)
	assert.Integer(t, 0, q.Status().FailedEmbeddings)
}
