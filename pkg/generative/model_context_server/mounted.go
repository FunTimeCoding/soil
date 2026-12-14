package model_context_server

func (s *Server) Mounted() bool {
	return s.Lifecycle != nil
}
