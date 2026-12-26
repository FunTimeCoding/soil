package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/event_query"
)

func (s *Store) Events(x context.Context, q *event_query.Query) ([]event.Event, error) {
	g := s.database.WithContext(x).Model(event.Stub())

	if start, started := q.Window().Start(); started {
		g = g.Where("create_time >= ?", start)
	}

	if end, ended := q.Window().End(); ended {
		g = g.Where("create_time < ?", end)
	}

	if len(q.Kinds()) == 1 {
		g = g.Where("kind = ?", q.Kinds()[0])
	} else if len(q.Kinds()) > 1 {
		g = g.Where("kind IN ?", q.Kinds())
	}

	var result []event.Event

	if e := g.Order("create_time DESC").Limit(q.Limit()).Offset(q.Offset()).Find(
		&result,
	).Error; e != nil {
		return nil, e
	}

	if len(result) == 0 {
		return result, nil
	}

	var identifiers []uint

	for _, v := range result {
		identifiers = append(identifiers, v.Identifier)
	}

	metadata, f := s.EventMetadata(x, identifiers)

	if f != nil {
		return nil, f
	}

	for i := range result {
		result[i].Metadata = metadata[result[i].Identifier]
	}

	return result, nil
}
