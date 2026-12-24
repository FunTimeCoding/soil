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

func TestInterruptedPushLeavesNoDocument(t *testing.T) {
	d := connection.NewMemory()
	defer errors.PanicClose(d)
	migrate.AutoMigrate(t.Context(), d)
	s := store.New(d, constant.FixtureEmbedModel)
	assert.NoError(
		t,
		s.AddCollection(t.Context(), "notes", t.TempDir(), constant.DefaultGlob),
	)
	_, e := d.Exec(
		`CREATE TRIGGER refuse_metadata BEFORE INSERT ON document_metadata
		BEGIN SELECT RAISE(ABORT, 'refused'); END`,
	)
	assert.NoError(t, e)
	_, f := s.PushDocument(
		t.Context(),
		"notes",
		"alfa.md",
		"# Alfa\n\nzulu.\n",
		map[string][]string{
			constant.FixtureTagKey: {constant.FixtureBuildValue},
		},
		"2024-01-01T00:00:00Z",
	)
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
	assert.Integer(t, 0, documents)
	assert.Integer(t, 0, contents)
	assert.Error(t, f)
}
