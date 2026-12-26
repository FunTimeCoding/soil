package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/session_note"
)

func (s *Store) SaveSessionNote(x context.Context, n *session_note.Note) error {
	return s.database.WithContext(x).Save(n).Error
}
