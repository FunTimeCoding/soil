package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/note"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateNote(
	x context.Context,
	linkIdentifier int,
	text string,
) (*note.Note, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*note.Note, error) {
			return s.client.CreateNote(y, linkIdentifier, text)
		},
	)
}
