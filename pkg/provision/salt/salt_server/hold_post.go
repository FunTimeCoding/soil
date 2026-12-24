package salt_server

func (s *Server) HoldPost() {
	s.holdRequest("", "")
}
