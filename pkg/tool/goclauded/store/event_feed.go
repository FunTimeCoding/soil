package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/feed"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
)

func (s *Store) EventFeed(
	x context.Context,
	after uint,
	kinds []string,
	limit int,
) (*feed.Page[event.Event], error) {
	g := s.database.WithContext(x).Model(event.Stub()).Where(
		"identifier > ?",
		after,
	)

	if len(kinds) == 1 {
		g = g.Where("kind = ?", kinds[0])
	} else if len(kinds) > 1 {
		g = g.Where("kind IN ?", kinds)
	}

	var found []event.Event

	if e := g.Order("identifier ASC").Limit(limit + 1).Find(&found).Error; e != nil {
		return nil, e
	}

	result := feed.Cut(found, after, limit, event.Event.Cursor)

	if len(result.Records) == 0 {
		return result, nil
	}

	var identifiers []uint

	for _, v := range result.Records {
		identifiers = append(identifiers, v.Identifier)
	}

	metadata, f := s.EventMetadata(x, identifiers)

	if f != nil {
		return nil, f
	}

	for i := range result.Records {
		result.Records[i].Metadata = metadata[result.Records[i].Identifier]
	}

	return result, nil
}
