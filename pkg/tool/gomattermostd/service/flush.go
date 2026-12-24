package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
	"github.com/funtimecoding/soil/pkg/watch/digest"
	"github.com/funtimecoding/soil/pkg/watch/digest/event"
	"time"
)

func (s *Service) flush(
	x context.Context,
	root string,
	events []*event.Event,
	now time.Time,
) []error {
	subscriptions, e := s.store.Subscriptions(
		x,
		subscription_query.New().Root(root),
	)

	if e != nil {
		return []error{e}
	}

	identifiers := make([]uint, 0, len(subscriptions))

	for _, v := range subscriptions {
		identifiers = append(identifiers, v.Identifier)
	}

	s.pending.Retain(root, identifiers)
	var result []error

	for _, v := range subscriptions {
		combined := append(s.pending.Take(v.Identifier), events...)

		if len(combined) == 0 {
			continue
		}

		f := s.notifier.Notify(
			x,
			v.Callsign,
			digest.Build(v.Label(), combined),
			v.DeliveryMode(),
		)
		crossed, refused := s.outages.Note(v.Callsign, f)

		if crossed != nil {
			s.logger.Plain("%s", crossed)
		}

		if f == nil {
			s.pending.Done(v.Identifier)

			continue
		}

		s.pending.Keep(v.Identifier, root, combined, now)

		if refused != nil {
			result = append(result, refused)
		}
	}

	if len(events) == 0 {
		return result
	}

	if g := s.store.TouchRoot(context.WithoutCancel(x), root, now); g != nil {
		result = append(result, g)
	}

	return result
}
