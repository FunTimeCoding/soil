package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/journal_entry"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) AddVirtualJournalEntry(
	x context.Context,
	machine string,
	kind string,
	comments string,
) (*journal_entry.Entry, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*journal_entry.Entry, error) {
			return s.client.AddVirtualJournalEntry(y, machine, kind, comments)
		},
	)
}
