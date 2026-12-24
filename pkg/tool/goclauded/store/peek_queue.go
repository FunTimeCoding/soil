package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Store) PeekQueue(
	x context.Context,
	sessionIdentifier string,
	callsign string,
) ([]queue.Entry, error) {
	condition, arguments := sessionKeyMatch(sessionIdentifier, callsign)
	var result []queue.Entry

	if e := s.database.WithContext(x).Where(
		condition,
		arguments...,
	).Where(
		"consume_time IS NULL",
	).Order(
		constant.CreateTimeColumn,
	).Find(
		&result,
	).Error; e != nil {
		return nil, e
	}

	return result, nil
}
