package service

import (
	"github.com/funtimecoding/soil/pkg/openbao/face"
	"github.com/funtimecoding/soil/pkg/peer"
)

type Service struct {
	client face.OpenbaoClient
	guard  *peer.Guard
	mount  string
}
