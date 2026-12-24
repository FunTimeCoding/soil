package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"time"
)

func (s *Store) MustPrune(x context.Context, cutoff time.Time) []subscription.Subscription {
	result, e := s.Prune(x, cutoff)
	errors.Panic(e)

	return result
}
