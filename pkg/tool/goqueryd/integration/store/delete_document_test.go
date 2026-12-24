//go:build local

package store

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/integration/store_tester"
	"testing"
)

func TestDeleteDocument(t *testing.T) {
	s, o := store_tester.New(t).Open()
	assert.NoError(
		t,
		store_tester.Push(
			t.Context(),
			s.Store,
			o,
			"notes",
			"doomed.md",
			"# Doomed\n\nThis document will be deleted.\n",
			"",
		),
	)
	deleted := s.DeleteDocument("notes", "doomed.md")
	assert.True(t, deleted)
	entries := s.Documents("notes")
	assert.Count(t, 0, entries)
}

func TestDeleteDocumentNotFound(t *testing.T) {
	s, _ := store_tester.New(t).Open()
	deleted := s.DeleteDocument("notes", "nonexistent.md")
	assert.False(t, deleted)
}

func TestDeleteDocumentCleansOrphanedContent(t *testing.T) {
	s, o := store_tester.New(t).Open()
	assert.NoError(
		t,
		store_tester.Push(
			t.Context(),
			s.Store,
			o,
			"notes",
			"unique.md",
			"# Unique\n\nOnly one document uses this content.\n",
			"",
		),
	)
	s.DeleteDocument("notes", "unique.md")
	assert.Integer(t, 0, s.ContentCount())
}

func TestDeleteDocumentPreservesSharedContent(t *testing.T) {
	s, o := store_tester.New(t).Open()
	body := "# Shared\n\nTwo documents share this body.\n"
	assert.NoError(
		t,
		store_tester.Push(
			t.Context(),
			s.Store,
			o,
			"first",
			"shared.md",
			body,
			"",
		),
	)
	assert.NoError(
		t,
		store_tester.Push(
			t.Context(),
			s.Store,
			o,
			"second",
			"shared.md",
			body,
			"",
		),
	)
	s.DeleteDocument("first", "shared.md")
	assert.Integer(t, 1, s.ContentCount())
	d := s.Document("second/shared.md")
	assert.NotNil(t, d)
}

func TestDeleteDocumentRemovesFromSearch(t *testing.T) {
	s, o := store_tester.New(t).Open()
	assert.NoError(
		t,
		store_tester.Push(
			t.Context(),
			s.Store,
			o,
			"notes",
			"findable.md",
			"# Findable\n\nContains the keyword wolverine.\n",
			"",
		),
	)
	results := s.SearchKeyword("wolverine", 10, "", false, nil)
	assert.Count(t, 1, results)
	s.DeleteDocument("notes", "findable.md")
	results = s.SearchKeyword("wolverine", 10, "", false, nil)
	assert.Count(t, 0, results)
}
