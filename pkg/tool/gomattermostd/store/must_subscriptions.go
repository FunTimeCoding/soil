package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
)

func (s *Store) MustSubscriptions(
	q *subscription_query.Query,
) []subscription.Subscription {
	result, e := s.Subscriptions(q)
	errors.PanicOnError(e)

	return result
}
