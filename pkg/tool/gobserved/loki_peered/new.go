package loki_peered

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
)

func New(
	c face.LokiClient,
	g *peer.Guard,
) *Peered {
	return &Peered{client: c, guard: g}
}
