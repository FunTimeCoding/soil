package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/backrest/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
)

type Service struct {
	client face.BackrestClient
	guard  *peer.Guard
	unit   []string
	show   func(context.Context, string) (*show.Result, error)
}
