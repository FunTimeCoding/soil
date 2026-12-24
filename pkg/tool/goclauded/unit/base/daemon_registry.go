package base

import "github.com/prometheus/client_golang/prometheus"

func (s *Server) DaemonRegistry() *prometheus.Registry {
	return s.registry
}
