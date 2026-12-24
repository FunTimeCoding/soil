package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_turn"
)

func (s *Store) AddDecisionTurn(
	x context.Context,
	identifier uint,
	author constant.Author,
	content string,
) (*decision_turn.Turn, error) {
	if _, e := currentState(s.database.WithContext(x), identifier); e != nil {
		return nil, e
	}

	result := decision_turn.New(identifier, author, content)

	if e := s.database.WithContext(x).Create(result).Error; e != nil {
		return nil, e
	}

	return result, nil
}
