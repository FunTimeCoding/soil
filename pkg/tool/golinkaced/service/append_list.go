package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"slices"
)

func (s *Service) AppendList(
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

	if slices.Contains(existing.ListIdentifiers, listIdentifier) {
		return existing, nil
	}

	ids := append(existing.ListIdentifiers, listIdentifier)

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
