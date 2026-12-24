package store

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
	"gorm.io/gorm"
	"time"
)

func (s *Store) LastEventTime(x context.Context) (*time.Time, error) {
	var result event.Event
	e := s.database.WithContext(x).Order("time DESC").First(&result).Error

	if errors.Is(e, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if e != nil {
		return nil, e
	}

	return &result.Time, nil
}
