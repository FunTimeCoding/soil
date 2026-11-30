package service

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/peer"
)

func New(
	d face.DiscordClient,
	g *peer.Guard,
) *Service {
	return &Service{discord: d, guard: g}
}
