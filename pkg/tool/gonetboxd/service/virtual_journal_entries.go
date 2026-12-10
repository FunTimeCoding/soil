package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) VirtualJournalEntries(
	x context.Context,
	machine string,
	limit int32,
	offset int32,
) ([]*journal_entry.Entry, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*journal_entry.Entry, error) {
			return s.client.VirtualJournalEntries(y, machine, limit, offset)
		},
	)
}
