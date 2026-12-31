package base

func (s *Server) DropForge() *Server {
	s.option.Forge = nil

	return s
}
