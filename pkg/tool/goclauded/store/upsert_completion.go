package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
)

func (s *Store) UpsertCompletion(
	x context.Context,
	sessionIdentifier string,
	name string,
	kind string,
	topic string,
	message string,
) (*completion.Completion, error) {
	now := s.clock()
	var existing completion.Completion
	result := s.database.WithContext(x).Where(
		"session_identifier = ? AND topic = ?",
		sessionIdentifier,
		topic,
	).Limit(1).Find(&existing)

	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected > 0 {
		e := s.database.WithContext(x).Model(&existing).Updates(
			map[string]any{
				"name":                      name,
				"kind":                      kind,
				constant.SummaryColumn:      message,
				constant.CompleteTimeColumn: now,
			},
		).Error

		if e != nil {
			return nil, e
		}

		existing.Name = name
		existing.Kind = kind
		existing.Summary = message
		existing.CompleteTime = now

		return &existing, nil
	}

	var count int64

	if e := s.database.WithContext(x).Model(completion.Stub()).Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Count(&count).Error; e != nil {
		return nil, e
	}

	c := completion.New(sessionIdentifier, name, kind, topic, message)
	c.Sequence = int(count) + 1
	c.CompleteTime = now

	if e := s.database.WithContext(x).Create(c).Error; e != nil {
		return nil, e
	}

	return c, nil
}
