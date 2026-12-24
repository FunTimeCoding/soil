package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Store) Successor(x context.Context, serial string) (string, error) {
	var result []record.Record
	e := s.database.WithContext(x).
		Where("replaces = ?", serial).
		Limit(1).
		Find(&result).Error

	if e != nil || len(result) == 0 {
		return "", e
	}

	return result[0].Serial, nil
}
