package service

import "context"

func (s *Service) DeleteBranch(
	x context.Context,
	listIdentifier int,
) error {
	links, e := s.ListLinks(x, listIdentifier)

	if e != nil {
		return e
	}

	for _, l := range links {
		if f := s.DeleteLink(x, l.Identifier); f != nil {
			return f
		}
	}

	return s.DeleteList(x, listIdentifier)
}
