package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/sublime/view"
)

func (s *Service) OpenFile(
	x context.Context,
	path string,
) (*view.View, error) {
	if path == "" {
		return nil, validation.New("file_path is required")
	}

	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*view.View, error) {
			return s.client.OpenFile(y, path)
		},
	)
}
