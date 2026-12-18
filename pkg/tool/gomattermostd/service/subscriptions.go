package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
)

func (s *Service) Subscriptions(
	callsign string,
) ([]subscription.Subscription, error) {
	if e := s.requireSubscriptions(); e != nil {
		return nil, e
	}

	return s.store.Subscriptions(subscription_query.New().Callsign(callsign))
}
