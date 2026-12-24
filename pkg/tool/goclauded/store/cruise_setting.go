package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/cruise_setting"
)

func (s *Store) CruiseSetting(
	x context.Context,
	sessionIdentifier string,
) (*cruise_setting.Setting, error) {
	var result cruise_setting.Setting
	found := s.database.WithContext(x).Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Limit(1).Find(&result)

	if found.Error != nil {
		return nil, found.Error
	}

	if found.RowsAffected == 0 {
		return cruise_setting.New(sessionIdentifier, nil), nil
	}

	return &result, nil
}
