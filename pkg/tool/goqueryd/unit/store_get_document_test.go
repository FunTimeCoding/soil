package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/store_tester"
	"testing"
)

func TestGetDocumentByRelativePath(t *testing.T) {
	s := store_tester.New(t, store_tester.WithSearchFixture())
	d := s.Document("test/alfa.md")
	assert.FatalNotNil(t, d)
	assert.String(t, "Search Pipeline", d.Title)
	assert.StringContains(t, "hybrid search pipeline", d.Body)
}

func TestGetDocumentByVirtualPath(t *testing.T) {
	s := store_tester.New(t, store_tester.WithSearchFixture())
	d := s.Document("qmd://test/alfa.md")
	assert.FatalNotNil(t, d)
	assert.String(t, "Search Pipeline", d.Title)
	assert.String(t, "qmd://test/alfa.md", d.VirtualPath)
}

func TestFindDocumentMissIsNotFound(t *testing.T) {
	s := store_tester.New(t, store_tester.WithSearchFixture())
	d, found, e := s.FindDocument(t.Context(), "test/nonexistent.md")
	assert.NoError(t, e)
	assert.False(t, found)
	assert.Nil(t, d)
}

func TestGetDocumentWithContext(t *testing.T) {
	s := store_tester.New(t, store_tester.WithSearchFixture())
	s.AddContext("test", stringsConstant.Slash, "root context")
	d := s.Document("test/alfa.md")
	assert.FatalNotNil(t, d)
	assert.String(t, "root context", d.Context)
}
