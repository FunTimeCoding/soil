package pause_store

import "github.com/funtimecoding/soil/pkg/provision/model/pause"

func (s *Store) Current() (*pause.Pause, error) {
	var result []pause.Pause

	if e := s.mapper.Table(s.tableName).
		Order("created_at desc").
		Limit(1).
		Find(&result).Error; e != nil {
		return nil, e
	}

	if len(result) == 0 {
		return nil, nil
	}

	return &result[0], nil
}
