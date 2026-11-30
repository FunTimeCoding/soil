package model_context

func (s *Server) register() {
	s.registerDiscovery()
	s.registerReading()
	s.registerWriting()
}
