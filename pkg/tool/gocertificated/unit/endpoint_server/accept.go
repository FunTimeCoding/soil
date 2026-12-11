package endpoint_server

func (s *Server) accept() {
	for {
		c, e := s.listener.Accept()

		if e != nil {
			return
		}

		go s.serve(c)
	}
}
