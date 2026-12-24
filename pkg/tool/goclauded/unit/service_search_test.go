package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnrichSessionIndexesSearch(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("alfa", "alfa-slug")
	s.Transcript.EnrichSession(t.Context(), "alfa")
	r, e := s.Index.Search(t.Context(), "login bug", nil, 20)
	assert.NoError(t, e)
	assert.Integer(t, 1, len(r))
	assert.String(t, "alfa", r[0].Session)
}

func TestBackfillIndexesAndDropsVanished(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("alfa", "alfa-slug")
	s.WriteSessionFile("bravo", "bravo-slug")
	assert.Count(t, 0, s.Search.Backfill(t.Context()))
	r, e := s.Index.Search(t.Context(), "login bug", nil, 20)
	assert.NoError(t, e)
	assert.Integer(t, 2, len(r))
	system.Remove(filepath.Join(s.Harbor, "bravo.jsonl"))
	assert.Count(t, 0, s.Search.Backfill(t.Context()))
	r, e = s.Index.Search(t.Context(), "login bug", nil, 20)
	assert.NoError(t, e)
	assert.Integer(t, 1, len(r))
	assert.String(t, "alfa", r[0].Session)
}

func TestReadConversationTruncatesLongBlocks(t *testing.T) {
	s := service_tester.New(t)
	system.WriteFile(
		filepath.Join(s.Harbor, "long.jsonl"),
		[]byte(
			fmt.Sprintf(
				`{"uuid":"w1","type":"user","timestamp":"2026-10-08T01:00:00Z","message":{"role":"user","content":"%s"}}%s`,
				strings.Repeat("x", 2005),
				"\n",
			),
		),
		0644,
	)
	assert.Count(t, 0, s.Search.Backfill(t.Context()))
	blocks, e := s.Search.ReadConversation(t.Context(), "long", "w1", 0)
	assert.NoError(t, e)
	assert.Integer(t, 1, len(blocks))
	assert.String(
		t,
		join.Empty(strings.Repeat("x", 2000), "\n(5 more characters)"),
		blocks[0].Text,
	)
}

func TestDeletionResultCountsSearchEntries(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("doomed", "doomed-slug")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	s.Transcript.EnrichSession(t.Context(), "doomed")
	r, e := s.Session.DeleteSession(
		t.Context(),
		"doomed",
		s.Session.DeleteHash(t.Context(), "doomed"),
	)
	assert.NoError(t, e)
	assert.Integer(t, 2, int(r.SearchEntries))
	found, e := s.Index.Search(t.Context(), "login bug", nil, 20)
	assert.NoError(t, e)
	assert.Integer(t, 0, len(found))
}
