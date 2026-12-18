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
	empty, e := s.Current()
	assert.FatalOnError(t, e)
	assert.Nil(t, empty)
	first := pause.Stub()
	first.CreatedAt = time.Now()
	first.Reason = "alfa"
	assert.FatalOnError(t, s.Set(first))
	second := pause.Stub()
	second.CreatedAt = time.Now()
	second.Reason = "bravo"
	assert.FatalOnError(t, s.Set(second))
	current, f := s.Current()
	assert.FatalOnError(t, f)
	assert.String(t, "bravo", current.Reason)
	assert.FatalOnError(t, s.Clear())
	cleared, g := s.Current()
	assert.FatalOnError(t, g)
	assert.Nil(t, cleared)
}
