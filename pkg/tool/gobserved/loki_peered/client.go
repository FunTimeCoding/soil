package loki_peered

import "github.com/funtimecoding/soil/pkg/prometheus/face"

func (p *Peered) Client() face.LokiClient {
	return p.client
}
