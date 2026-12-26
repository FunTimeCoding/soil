package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/session_note"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/store"
	"path/filepath"
	"testing"
	"time"
)

func TestSessionNotePrunedPastItsWindow(t *testing.T) {
	d := lite.New(
		logger.New(t.Context()),
		filepath.Join(t.TempDir(), "gogitlabd.db"),
	)
	defer relational.CloseMapper(d)
	migrate.AutoMigrate(d)
	s := store.New(d)
	now := time.Now()
	assert.NoError(
		t,
		s.SaveSessionNote(
			t.Context(),
			session_note.New(
				constant.FixtureInstance,
				41,
				"kilo",
				now.Add(-2*constant.SessionNoteWindow),
			),
		),
	)
	assert.NoError(
		t,
		s.SaveSessionNote(
			t.Context(),
			session_note.New(constant.FixtureInstance, 42, "lima", now),
		),
	)
	assert.NoError(
		t,
		s.PruneSessionNotes(t.Context(), now.Add(-constant.SessionNoteWindow)),
	)
	old, e := s.SessionNote(t.Context(), constant.FixtureInstance, 41)
	assert.NoError(t, e)
	assert.Nil(t, old)
	recent, f := s.SessionNote(t.Context(), constant.FixtureInstance, 42)
	assert.NoError(t, f)
	assert.String(t, "lima", recent.Callsign)
}
