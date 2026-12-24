package search

import "context"

func (s *Service) MatchingBlocks(
	x context.Context,
	session string,
	query string,
	kinds []string,
) (map[string]bool, error) {
	return s.search.MatchingBlocks(x, session, query, kinds)
}
