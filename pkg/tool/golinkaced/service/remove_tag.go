package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
)

func (s *Service) RemoveTag(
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

	var ids []int

	for _, v := range existing.TagIdentifiers {
		if v != tagIdentifier {
			ids = append(ids, v)
		}
	}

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
