package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/migrate"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"github.com/funtimecoding/soil/pkg/provision/pause_store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"testing"
	"time"
)

func TestPauseStoreKeepsOnlyLatestPause(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigratePause(m, "pauses")
	s := pause_store.New(m, "pauses")
	empty, e := s.Current(t.Context())
	assert.NoError(t, e)
	assert.Nil(t, empty)
	first := pause.Stub()
	first.Start = time.Now()
	first.Reason = "alfa"
	assert.NoError(t, s.Set(t.Context(), first))
	second := pause.Stub()
	second.Start = time.Now()
	second.Reason = "bravo"
	assert.NoError(t, s.Set(t.Context(), second))
	current, f := s.Current(t.Context())
	assert.NoError(t, f)
	assert.String(t, "bravo", current.Reason)
	assert.NoError(t, s.Clear(t.Context()))
	cleared, g := s.Current(t.Context())
	assert.NoError(t, g)
	assert.Nil(t, cleared)
}
