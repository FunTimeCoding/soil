package model_context_server

import "net/http"

func (s *Server) ManualRedirectClient() *http.Client {
	return s.pool.ManualRedirectClient()
}
