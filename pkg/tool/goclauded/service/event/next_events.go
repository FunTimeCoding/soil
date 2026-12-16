package event

import "github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"

func (s *Service) NextEvents(
	name string,
	kinds []string,
	override *uint,
	limit int,
) ([]event.Event, error) {
	subscription, e := s.store.Subscribe(name, kinds)

	if e != nil {
		return nil, e
	}

	from := subscription.EventIdentifier

	if override != nil {
		from = *override
	}

	page, e := s.store.EventFeed(from, subscription.KindList(), limit)

	if e != nil {
		return nil, e
	}

	if len(page.Records) == 0 {
		return page.Records, nil
	}

	if e := s.store.SetSubscriptionPosition(name, page.Next); e != nil {
		return nil, e
	}

	return page.Records, nil
}
