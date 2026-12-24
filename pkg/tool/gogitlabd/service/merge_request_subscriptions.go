package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/subscription_query"
)

func (s *Service) MergeRequestSubscriptions(
	x context.Context,
	callsign string,
) ([]subscription.Subscription, error) {
	if e := s.requireWatches(); e != nil {
		return nil, e
	}

	return s.store.Subscriptions(x, subscription_query.New().Callsign(callsign))
}
