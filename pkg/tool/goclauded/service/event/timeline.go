package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/event_query"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/timeline"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/argument"
	"time"
)

func (s *Service) Timeline(
	x context.Context,
	a argument.Timeline,
) ([]*timeline.Entry, error) {
	fetch := a.Limit + a.Offset
	w := window.Whole()

	if a.Start != "" {
		t, e := time.Parse(time.RFC3339, a.Start)

		if e == nil {
			w.WithStart(t)
		}
	}

	if a.End != "" {
		t, e := time.Parse(time.RFC3339, a.End)

		if e == nil {
			w.WithEnd(t)
		}
	}

	q := event_query.New().SetLimit(fetch).SetWindow(w)

	if len(a.Kinds) > 0 {
		q.SetKinds(a.Kinds)
	}

	events, e := s.store.Events(x, q)

	if e != nil {
		return nil, e
	}

	sessionIDs := map[string]bool{}

	for _, v := range events {
		if v.SessionIdentifier != "" {
			sessionIDs[v.SessionIdentifier] = true
		}
	}

	aliases := s.resolveAliases(x, sessionIDs)
	var entries []*timeline.Entry

	for _, v := range events {
		entry := timeline.FromEvent(
			v.Identifier,
			v.SessionIdentifier,
			v.Kind,
			v.Actor,
			v.Metadata,
			v.CreateTime,
		)
		entry.Alias = aliases[v.SessionIdentifier]
		entry.Full = a.Full
		entries = append(entries, entry)
	}

	if len(a.Kinds) == 0 || hasMemoryKind(a.Kinds) {
		entries = append(entries, s.memory.FetchVersions(x, a.Start, fetch)...)
	}

	return timeline.Merge(entries, a.Limit, a.Offset), nil
}
