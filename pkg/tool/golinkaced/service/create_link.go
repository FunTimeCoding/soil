package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateLink(
	x context.Context,
	l string,
	title string,
	listIdentifier int,
	tags []string,
) (*link.Link, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*link.Link, error) {
			return s.client.CreateLink(y, l, title, listIdentifier, tags)
		},
	)
}
