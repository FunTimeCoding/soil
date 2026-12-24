package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/store_tester"
	"testing"
)

func TestListDocuments(t *testing.T) {
	s := store_tester.New(t, store_tester.WithSearchFixture())
	entries := s.Documents("test")
	assert.Count(t, 5, entries)
}

func TestListDocumentsEmptyCollection(t *testing.T) {
	s := store_tester.New(t)
	entries := s.Documents("nonexistent")
	assert.Count(t, 0, entries)
}
