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

func TestInterruptedEmbeddingDeleteKeepsBoth(t *testing.T) {
	d := connection.NewMemory()
	defer errors.PanicClose(d)
	migrate.AutoMigrate(t.Context(), d)
	s := store.New(d, constant.FixtureEmbedModel)
	hash := content_hash.Sum("# Alfa\n\nzulu.\n")
	assert.NoError(
		t,
		s.SaveEmbeddings(
			t.Context(),
			hash,
			[]record.Chunk{
				{Sequence: 0, Position: 0, Vector: []float32{1, 0}},
				{Sequence: 1, Position: 1, Refusal: "over the window"},
			},
			"2024-01-01T00:00:00Z",
		),
	)
	_, e := d.Exec(
		`CREATE TRIGGER refuse_failure BEFORE DELETE ON embedding_failure
		BEGIN SELECT RAISE(ABORT, 'refused'); END`,
	)
	assert.NoError(t, e)
	f := s.DeleteEmbeddings(t.Context(), hash)
	var embeddings int
	var failures int
	assert.NoError(
		t,
		d.QueryRow("SELECT COUNT(*) FROM embedding").Scan(&embeddings),
	)
	assert.NoError(
		t,
		d.QueryRow("SELECT COUNT(*) FROM embedding_failure").Scan(&failures),
	)
	assert.Integer(t, 1, embeddings)
	assert.Integer(t, 1, failures)
	assert.Error(t, f)
}
