package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Store) DrainImmediateQueue(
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
	).Where(
		"immediate = ?",
		true,
	).Order(
		constant.CreateTimeColumn,
	).Find(
		&result,
	).Error; e != nil {
		return nil, e
	}

	if e := s.consume(x, result); e != nil {
		return nil, e
	}

	return result, nil
}
