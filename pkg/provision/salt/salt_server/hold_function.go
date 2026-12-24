package salt_server

func (s *Server) HoldFunction(function string) {
	s.holdRequest("", function)
}
