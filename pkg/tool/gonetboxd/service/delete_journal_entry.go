package service

import "context"

func (s *Service) DeleteJournalEntry(
	x context.Context,
	identifier int32,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.DeleteJournalEntry(y, identifier)
		},
	)
}
