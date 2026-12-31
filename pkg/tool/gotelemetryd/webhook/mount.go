package webhook

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (s *Server) Mount(g *guard.Mux) {
	g.Open(constant.EnvelopePattern, s.envelope)
}
