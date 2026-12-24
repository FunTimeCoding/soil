package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
)

func (s *Service) NextEvents(
	x context.Context,
	name string,
	kinds []string,
	override *uint,
	limit int,
) ([]event.Event, error) {
	subscription, e := s.store.Subscribe(x, name, kinds)

	if e != nil {
		return nil, e
	}

	from := subscription.EventIdentifier

	if override != nil {
		from = *override
	}

	page, e := s.store.EventFeed(x, from, subscription.KindList(), limit)

	if e != nil {
		return nil, e
	}

	if len(page.Records) == 0 {
		return page.Records, nil
	}

	if e := s.store.SetSubscriptionPosition(x, name, page.Next); e != nil {
		return nil, e
	}

	return page.Records, nil
}
