package name_server

func (s *Server) Address() string {
	return s.connection.LocalAddr().String()
}
