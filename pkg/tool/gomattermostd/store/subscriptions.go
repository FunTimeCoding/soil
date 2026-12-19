package store

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
)

func (s *Store) Subscriptions(
	q *subscription_query.Query,
) ([]subscription.Subscription, error) {
	var result []subscription.Subscription
	c := q.Criteria()

	switch c.Criterion {
	case constant.SubscriptionCallsignCriterion:
		return result, s.database.
			Where("callsign = ?", c.Callsign).
			Order("last_event_time DESC").
			Find(&result).Error
	case constant.SubscriptionRootCriterion:
		return result, s.database.
			Where("root_identifier = ?", c.Root).
			Find(&result).Error
	default:
		return nil, validation.New(constant.SubscriptionQueryUnset)
	}
}
