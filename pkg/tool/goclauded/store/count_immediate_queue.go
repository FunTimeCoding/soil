package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"time"
)

func (s *Store) countImmediateQueue(
	x context.Context,
	sessionIdentifier string,
	callsign string,
	since time.Time,
) (int64, error) {
	condition, arguments := sessionKeyMatch(sessionIdentifier, callsign)
	var pushed int64

	if e := s.database.WithContext(x).Model(queue.Stub()).Where(
		condition,
		arguments...,
	).Where(
		"immediate = ? AND released = ?",
		true,
		false,
	).Where(
		"COALESCE(promote_time, create_time) > ?",
		since,
	).Count(&pushed).Error; e != nil {
		return 0, e
	}

	var released int64

	if e := s.database.WithContext(x).Model(queue.Stub()).Where(
		condition,
		arguments...,
	).Where(
		"released = ? AND promote_time > ?",
		true,
		since,
	).Distinct(constant.PromoteTimeColumn).Count(&released).Error; e != nil {
		return 0, e
	}

	return pushed + released, nil
}
