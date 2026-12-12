package service

import "context"

func (s *Service) DeleteJournalEntry(
	x context.Context,
	identifier int64,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.DeleteJournalEntry(y, identifier)
		},
	)
}
