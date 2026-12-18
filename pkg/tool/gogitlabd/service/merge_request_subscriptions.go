package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/subscription_query"
)

func (s *Service) MergeRequestSubscriptions(
	callsign string,
) ([]subscription.Subscription, error) {
	if e := s.requireWatches(); e != nil {
		return nil, e
	}

	return s.store.Subscriptions(subscription_query.New().Callsign(callsign))
}
