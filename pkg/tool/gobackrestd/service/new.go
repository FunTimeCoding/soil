package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/backrest/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
)

func New(
	c face.BackrestClient,
	g *peer.Guard,
	unit []string,
	s func(context.Context, string) (*show.Result, error),
) *Service {
	return &Service{client: c, guard: g, unit: unit, show: s}
}
