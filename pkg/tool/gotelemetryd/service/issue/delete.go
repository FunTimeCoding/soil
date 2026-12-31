package issue

import "context"

func (s *Service) Delete(
	x context.Context,
	identifier uint,
) error {
	return s.store.DeleteIssue(x, identifier)
}
