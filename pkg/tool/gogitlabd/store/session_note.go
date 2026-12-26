package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/session_note"
)

func (s *Store) SessionNote(
	x context.Context,
	instance string,
	identifier int64,
) (*session_note.Note, error) {
	var result []*session_note.Note
	e := s.database.WithContext(x).
		Where("instance = ? AND identifier = ?", instance, identifier).
		Limit(1).
		Find(&result).Error

	if e != nil || len(result) == 0 {
		return nil, e
	}

	return result[0], nil
}
