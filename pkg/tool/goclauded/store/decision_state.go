package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Store) DecisionState(x context.Context, identifier uint) (constant.State, error) {
	return currentState(s.database.WithContext(x), identifier)
}
