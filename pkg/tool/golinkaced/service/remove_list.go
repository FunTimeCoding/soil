package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
)

func (s *Service) RemoveList(
	x context.Context,
	linkIdentifier int,
	listName string,
) (*link.Link, error) {
	listIdentifier, e := s.ResolveList(x, listName)

	if e != nil {
		return nil, e
	}

	existing, f := s.link(x, linkIdentifier)

	if f != nil {
		return nil, f
	}

	var ids []int

	for _, v := range existing.ListIdentifiers {
		if v != listIdentifier {
			ids = append(ids, v)
		}
	}

	return s.updateLink(
		x,
		linkIdentifier,
		map[string]any{
			"url":   existing.Link,
			"lists": ids,
			"tags":  existing.TagIdentifiers,
		},
	)
}
