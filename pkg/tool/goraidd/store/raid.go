package store

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"gorm.io/gorm"
)

func (s *Store) Raid(
	x context.Context,
	identifier uint,
) (*raid.Raid, error) {
	result := raid.Stub()
	e := s.mapper.WithContext(x).First(result, identifier).Error

	if errors.Is(e, gorm.ErrRecordNotFound) {
		return nil, not_found.New("raid", identifier)
	}

	return result, e
}
