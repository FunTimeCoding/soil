package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
)

func (s *Service) Subscriptions(
	x context.Context,
	callsign string,
) ([]subscription.Subscription, error) {
	if e := s.requireSubscriptions(); e != nil {
		return nil, e
	}

	return s.store.Subscriptions(x, subscription_query.New().Callsign(callsign))
}
