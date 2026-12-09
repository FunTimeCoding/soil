package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"slices"
)

func (s *Store) RestoreCallsign(identifier string) (string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	var i session.Session
	found := s.database.Where("identifier = ?", identifier).Limit(1).Find(&i)

	if found.Error != nil || found.RowsAffected == 0 {
		return "", found.Error
	}

	if c := i.CallsignValue(); c != "" {
		return c, nil
	}

	available, e := s.AvailableNames()

	if e != nil {
		return "", e
	}

	name := i.Name

	if !slices.Contains(available, name) {
		if name, e = s.NextName(); e != nil || name == "" {
			return "", e
		}
	}

	if f := s.database.Model(&i).Updates(
		map[string]any{constant.Callsign: name, constant.SessionName: name},
	).Error; f != nil {
		return "", f
	}

	return name, nil
}
