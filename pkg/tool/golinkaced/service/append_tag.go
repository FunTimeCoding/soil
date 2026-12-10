package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"slices"
)

func (s *Service) AppendTag(
	x context.Context,
	linkIdentifier int,
	tagName string,
) (*link.Link, error) {
	tagIdentifier, e := s.resolveTag(x, tagName)

	if e != nil {
		return nil, e
	}

	existing, f := s.link(x, linkIdentifier)

	if f != nil {
		return nil, f
	}

	if slices.Contains(existing.TagIdentifiers, tagIdentifier) {
		return existing, nil
	}

	ids := append(existing.TagIdentifiers, tagIdentifier)

	return s.updateLink(
		x,
		linkIdentifier,
		map[string]any{
			"url":   existing.Link,
			"lists": existing.ListIdentifiers,
			"tags":  ids,
		},
	)
}
