package instance_client

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
)

type Client[C face.Closer] struct {
	client C
	guard  *peer.Guard
}
