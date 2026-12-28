package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/domain/content_hash"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
	"testing"
)

func TestInterruptedEmbeddingLeavesDocumentPending(t *testing.T) {
	d := connection.NewMemory()
	defer errors.PanicClose(d)
	migrate.AutoMigrate(t.Context(), d)
	s := store.New(d, constant.FixtureEmbedModel)
	assert.NoError(
		t,
		s.AddCollection(t.Context(), "notes", t.TempDir(), constant.DefaultGlob),
	)
	body := "# Alfa\n\nzulu.\n"
	_, e := s.PushDocument(
		t.Context(),
		"notes",
		"alfa.md",
		body,
		nil,
		"2024-01-01T00:00:00Z",
	)
	assert.NoError(t, e)
	_, f := d.Exec(
		`CREATE TRIGGER refuse_second BEFORE INSERT ON embedding
		WHEN NEW.sequence = 1
		BEGIN SELECT RAISE(ABORT, 'refused'); END`,
	)
	assert.NoError(t, f)
	g := s.SaveEmbeddings(
		t.Context(),
		content_hash.Sum(body),
		[]record.Chunk{
			{Sequence: 0, Position: 0, Vector: []float32{1, 0}},
			{Sequence: 1, Position: 1, Vector: []float32{0, 1}},
		},
		"2024-01-01T00:00:00Z",
	)
	pending, h := s.PendingEmbeddings(t.Context())
	assert.NoError(t, h)
	assert.Count(t, 1, pending)
	assert.Error(t, g)
}
