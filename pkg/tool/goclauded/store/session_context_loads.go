package store

import "github.com/funtimecoding/soil/pkg/tool/goclauded/store/context_load"

func (s *Store) SessionContextLoads(
	sessionIdentifier string,
) ([]context_load.Load, error) {
	var result []context_load.Load

	return result, s.database.Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Order("load_time, identifier").Find(&result).Error
}
