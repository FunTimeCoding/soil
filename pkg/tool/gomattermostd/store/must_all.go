package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
)

func (s *Store) MustAll(x context.Context) []subscription.Subscription {
	result, e := s.All(x)
	errors.Panic(e)

	return result
}
