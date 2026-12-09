package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/sublime/view"
)

func (s *Service) CreateView(
	x context.Context,
	title string,
	content string,
	syntax string,
) (*view.View, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*view.View, error) {
			return s.client.CreateView(y, title, content, syntax)
		},
	)
}
