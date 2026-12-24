package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store"
	"testing"
)

func TestInterruptedCollectionDeleteKeepsDocuments(t *testing.T) {
	d := connection.NewMemory()
	defer errors.PanicClose(d)
	migrate.AutoMigrate(t.Context(), d)
	s := store.New(d, constant.FixtureEmbedModel)
	assert.NoError(
		t,
		s.AddCollection(t.Context(), "notes", t.TempDir(), constant.DefaultGlob),
	)
	_, e := s.PushDocument(
		t.Context(),
		"notes",
		"alfa.md",
		"# Alfa\n\nzulu.\n",
		nil,
		"2024-01-01T00:00:00Z",
	)
	assert.NoError(t, e)
	_, f := d.Exec(
		`CREATE TRIGGER refuse_collection BEFORE DELETE ON collection
		BEGIN SELECT RAISE(ABORT, 'refused'); END`,
	)
	assert.NoError(t, f)
	_, g := s.DeleteCollection(t.Context(), "notes")
	var documents int
	var contents int
	assert.NoError(
		t,
		d.QueryRow("SELECT COUNT(*) FROM document").Scan(&documents),
	)
	assert.NoError(
		t,
		d.QueryRow("SELECT COUNT(*) FROM content").Scan(&contents),
	)
	assert.Integer(t, 1, documents)
	assert.Integer(t, 1, contents)
	assert.Error(t, g)
}
