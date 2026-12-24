package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/argument/edit_session"
)

func (s *Store) EditSession(
	x context.Context,
	identifier string,
	a *edit_session.Session,
) error {
	updates := map[string]any{}

	if a.Alias != nil {
		if *a.Alias == "" {
			updates[constant.Alias] = nil
		} else {
			updates[constant.Alias] = *a.Alias
		}
	}

	if a.Description != nil {
		updates[constant.Description] = *a.Description
	}

	if a.Topic != nil {
		updates[constant.Topic] = *a.Topic
	}

	if a.Files != nil {
		updates[constant.Files] = *a.Files
	}

	if len(updates) == 0 {
		return nil
	}

	updates[constant.LastSeenColumn] = s.clock()

	return s.database.WithContext(x).Model(session.Stub()).Where(
		"identifier = ?",
		identifier,
	).Updates(
		updates,
	).Error
}
