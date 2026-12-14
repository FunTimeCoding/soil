package model_context_server

func (s *Server) Address(target string) string {
	return s.origin(s.Port).Target(target).String()
}
