package salt_server

func (s *Server) holdRequest(
	path string,
	function string,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.held = path
	s.function = function
	s.hold = make(chan struct{})
	s.holding = make(chan struct{}, 1)
}
