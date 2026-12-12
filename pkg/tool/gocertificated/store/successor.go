package store

import "github.com/funtimecoding/soil/pkg/tool/gocertificated/store/record"

func (s *Store) Successor(serial string) (string, error) {
	var result []record.Record
	e := s.database.
		Where("replaces = ?", serial).
		Limit(1).
		Find(&result).Error

	if e != nil || len(result) == 0 {
		return "", e
	}

	return result[0].Serial, nil
}
