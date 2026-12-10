package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/note"
	"github.com/funtimecoding/soil/pkg/linkace/page"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) LinkNotesPage(
	x context.Context,
	linkIdentifier int,
	p int,
) (*page.Page[*note.Note], error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*page.Page[*note.Note], error) {
			return s.client.NotesByLinkPage(y, linkIdentifier, p)
		},
	)
}
