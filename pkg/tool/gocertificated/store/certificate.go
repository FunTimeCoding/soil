package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Store) Certificate(x context.Context, serial string) (*record.Record, error) {
	var result []record.Record
	e := s.database.WithContext(x).
		Where("serial = ?", serial).
		Limit(1).
		Find(&result).Error

	if e != nil {
		return nil, e
	}

	if len(result) == 0 {
		return nil, not_found.New(constant.SerialParameter, serial)
	}

	return &result[0], nil
}
