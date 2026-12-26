package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/session_note"
	"time"
)

func (s *Store) PruneSessionNotes(x context.Context, cutoff time.Time) error {
	return s.database.WithContext(x).
		Where("post_time < ?", cutoff).
		Delete(session_note.Stub()).Error
}
