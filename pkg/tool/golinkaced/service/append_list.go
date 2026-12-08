package service

import "slices"

import "github.com/funtimecoding/soil/pkg/linkace/link"

func (s *Service) AppendList(
	linkIdentifier int,
	listName string,
) (*link.Link, error) {
	listIdentifier, e := s.ResolveList(listName)

	if e != nil {
		return nil, e
	}

	existing, f := s.link(linkIdentifier)

	if f != nil {
		return nil, f
	}

	if slices.Contains(existing.ListIdentifiers, listIdentifier) {
		return existing, nil
	}

	ids := append(existing.ListIdentifiers, listIdentifier)

	return s.updateLink(
		linkIdentifier,
		map[string]any{
			"url":   existing.Link,
			"lists": ids,
			"tags":  existing.TagIdentifiers,
		},
	)
}
