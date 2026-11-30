package service

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/peer"
)

type Service struct {
	discord face.DiscordClient
	guard   *peer.Guard
}
