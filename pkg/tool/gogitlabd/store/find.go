package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/subscription_query"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/watched_request"
)

func (s *Store) Find(
	x context.Context,
	callsign string,
	k *watched_request.Key,
) (*subscription.Subscription, bool, error) {
	all, e := s.Subscriptions(x, subscription_query.New().Request(k))

	if e != nil {
		return nil, false, e
	}

	for _, v := range all {
		if v.Callsign == callsign {
			return &v, true, nil
		}
	}

	return nil, false, nil
}
