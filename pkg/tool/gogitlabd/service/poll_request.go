package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/domain/request_change"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_event"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/watched_request"
	"time"
)

func (s *Service) pollRequest(
	x context.Context,
	k *watched_request.Key,
	subscriptions []subscription.Subscription,
	due bool,
	now time.Time,
) []error {
	before, known, e := s.store.Snapshot(x, k)

	if e != nil {
		return []error{e}
	}

	after, d, f := s.observe(x, k)

	if not_found.Is(f) {
		return s.finish(x, k, subscriptions, "no longer found")
	}

	if f != nil {
		return []error{f}
	}

	actor := request_change.Actor(d)

	if !known {
		if g := s.baseline(x, k, after); g != nil {
			return []error{g}
		}

		return s.finishIf(x, k, subscriptions, after, actor)
	}

	after.Settle(before)
	after.LastNote = before.LastNote
	var events []*request_event.Event

	if after.NotesMoved(before) {
		notes, g := s.requestNotes(x, k, before.LastNote)

		if g != nil {
			return []error{g}
		}

		for _, n := range notes {
			after.LastNote = max(after.LastNote, n.Identifier)

			if n.System {
				continue
			}

			callsign, h := s.noteCallsign(x, k.Instance, n.Identifier)

			if h != nil {
				return []error{h}
			}

			events = append(events, request_change.Comment(n, callsign, now))
		}
	}

	for _, v := range request_change.Compare(before, after, actor, now) {
		events = append(events, request_event.New(v, ""))
	}

	if g := s.store.SaveSnapshot(x, after); g != nil {
		return []error{g}
	}

	result := s.deliver(x, k, subscriptions, events, due, now)

	return append(result, s.finishIf(x, k, subscriptions, after, actor)...)
}
