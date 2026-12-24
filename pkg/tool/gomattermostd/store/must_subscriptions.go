package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
)

func (s *Store) MustSubscriptions(
	x context.Context,
	q *subscription_query.Query,
) []subscription.Subscription {
	result, e := s.Subscriptions(x, q)
	errors.Panic(e)

	return result
}
