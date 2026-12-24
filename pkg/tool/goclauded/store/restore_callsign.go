package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"slices"
)

func (s *Store) RestoreCallsign(x context.Context, identifier string) (string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	var i session.Session
	found := s.database.WithContext(x).Where("identifier = ?", identifier).Limit(
		1,
	).Find(
		&i,
	)

	if found.Error != nil || found.RowsAffected == 0 {
		return "", found.Error
	}

	if c := i.CallsignValue(); c != "" {
		return c, nil
	}

	available, e := s.AvailableNames(x)

	if e != nil {
		return "", e
	}

	name := i.Name

	if !slices.Contains(available, name) {
		if name, e = s.NextName(x); e != nil || name == "" {
			return "", e
		}
	}

	if f := s.database.WithContext(x).Model(&i).Updates(
		map[string]any{constant.Callsign: name, constant.SessionName: name},
	).Error; f != nil {
		return "", f
	}

	return name, nil
}
