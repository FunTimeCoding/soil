package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/note"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) UpdateNote(
	x context.Context,
	identifier int,
	text string,
) (*note.Note, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*note.Note, error) {
			return s.client.UpdateNote(y, identifier, text)
		},
	)
}
