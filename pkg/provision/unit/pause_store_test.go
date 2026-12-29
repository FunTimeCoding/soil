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
	_, e = s.Set(t.Context(), first)
	assert.NoError(t, e)
	second := pause.Stub()
	second.Start = time.Now()
	second.Reason = "bravo"
	_, e = s.Set(t.Context(), second)
	assert.NoError(t, e)
	current, f := s.Current(t.Context())
	assert.NoError(t, f)
	assert.String(t, "bravo", current.Reason)
	assert.NoError(t, s.Clear(t.Context()))
	cleared, g := s.Current(t.Context())
	assert.NoError(t, g)
	assert.Nil(t, cleared)
}

func TestPauseStoreSetLeavesArgumentUntouched(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigratePause(m, "pauses")
	s := pause_store.New(m, "pauses")
	p := pause.Stub()
	p.Start = time.Now()
	p.Reason = "charlie"
	stored, e := s.Set(t.Context(), p)
	assert.NoError(t, e)
	assert.Integer(t, 0, int(p.Identifier))
	assert.True(t, stored.Identifier > 0)
	assert.String(t, "charlie", stored.Reason)
}

func TestPauseStoreKeepsOneRow(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigratePause(m, "pauses")
	s := pause_store.New(m, "pauses")

	for _, reason := range []string{"delta", "echo"} {
		p := pause.Stub()
		p.Start = time.Now()
		p.Reason = reason
		_, e := s.Set(t.Context(), p)
		assert.NoError(t, e)
	}

	var count int64
	assert.NoError(t, m.Table("pauses").Count(&count).Error)
	assert.Integer(t, 1, int(count))
}
