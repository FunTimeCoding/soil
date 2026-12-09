package service

import "context"

func (s *Service) DeletePage(
	x context.Context,
	identifier string,
	draft bool,
) error {
	return s.confluenceGuard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			if draft {
				return s.confluence.DeleteDraft(y, identifier)
			}

			return s.confluence.Delete(y, identifier)
		},
	)
}
