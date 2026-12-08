package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/store_tester"
	"testing"
)

func TestGetDocumentByRelativePath(t *testing.T) {
	s := store_tester.New(t).IndexedTestStore()
	d := s.MustGetDocument("test/alfa.md")
	assert.FatalNotNil(t, d)
	assert.String(t, "Search Pipeline", d.Title)
	assert.StringContains(t, "hybrid search pipeline", d.Body)
}

func TestGetDocumentByVirtualPath(t *testing.T) {
	s := store_tester.New(t).IndexedTestStore()
	d := s.MustGetDocument("qmd://test/alfa.md")
	assert.FatalNotNil(t, d)
	assert.String(t, "Search Pipeline", d.Title)
	assert.String(t, "qmd://test/alfa.md", d.VirtualPath)
}

func TestFindDocumentMissIsNotFound(t *testing.T) {
	s := store_tester.New(t).IndexedTestStore()
	d, found, e := s.FindDocument("test/nonexistent.md")
	assert.FatalOnError(t, e)
	assert.False(t, found)
	assert.Nil(t, d)
}

func TestGetDocumentWithContext(t *testing.T) {
	s := store_tester.New(t).IndexedTestStore()
	s.AddContext("test", stringsConstant.Slash, "root context")
	d := s.MustGetDocument("test/alfa.md")
	assert.FatalNotNil(t, d)
	assert.String(t, "root context", d.Context)
}
