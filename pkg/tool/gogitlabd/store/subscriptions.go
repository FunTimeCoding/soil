package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/subscription_query"
)

func (s *Store) Subscriptions(
	x context.Context,
	q *subscription_query.Query,
) ([]subscription.Subscription, error) {
	var result []subscription.Subscription
	c := q.Criteria()
	statement := s.database.WithContext(x).Order("identifier")

	switch c.Criterion {
	case constant.SubscriptionCallsignCriterion:
		statement = statement.Where("callsign = ?", c.Callsign)
	case constant.SubscriptionRequestCriterion:
		statement = statement.Where(
			"instance = ? AND project = ? AND request = ?",
			c.Request.Instance,
			c.Request.Project,
			c.Request.Request,
		)
	default:
		return nil, validation.New(constant.SubscriptionQueryUnset)
	}

	return result, statement.Find(&result).Error
}
