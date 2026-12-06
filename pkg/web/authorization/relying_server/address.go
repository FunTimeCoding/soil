package relying_server

func (s *Server) Address(path string) string {
	return s.served.Address(path)
}
