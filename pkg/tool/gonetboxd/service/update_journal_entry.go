package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) UpdateJournalEntry(
	x context.Context,
	identifier int64,
	kind string,
	comments string,
) (*journal_entry.Entry, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*journal_entry.Entry, error) {
			return s.client.UpdateJournalEntry(y, identifier, kind, comments)
		},
	)
}
