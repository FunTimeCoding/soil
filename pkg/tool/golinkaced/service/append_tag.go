package service

import "slices"

import "github.com/funtimecoding/soil/pkg/linkace/link"

func (s *Service) AppendTag(
	linkIdentifier int,
	tagName string,
) (*link.Link, error) {
	tagIdentifier, e := s.resolveTag(tagName)

	if e != nil {
		return nil, e
	}

	existing, f := s.link(linkIdentifier)

	if f != nil {
		return nil, f
	}

	if slices.Contains(existing.TagIdentifiers, tagIdentifier) {
		return existing, nil
	}

	ids := append(existing.TagIdentifiers, tagIdentifier)

	return s.updateLink(
		linkIdentifier,
		map[string]any{
			"url":   existing.Link,
			"lists": existing.ListIdentifiers,
			"tags":  ids,
		},
	)
}
