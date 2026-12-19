package instance_client

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
)

func New[C face.Closer](
	client C,
	g *peer.Guard,
) *Client[C] {
	return &Client[C]{client: client, guard: g}
}
