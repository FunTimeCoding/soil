package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/subscription_query"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/watched_request"
)

func (s *Service) forget(x context.Context, k *watched_request.Key) error {
	remaining, e := s.store.Subscriptions(
		x,
		subscription_query.New().Request(k),
	)

	if e != nil {
		return e
	}

	identifiers := make([]uint, 0, len(remaining))

	for _, v := range remaining {
		identifiers = append(identifiers, v.Identifier)
	}

	s.pending.Retain(k.String(), identifiers)

	return s.store.DropOrphan(x, k)
}
