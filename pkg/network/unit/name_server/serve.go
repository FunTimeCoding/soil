package name_server

func (s *Server) serve() {
	buffer := make([]byte, 1500)

	for {
		n, peer, e := s.connection.ReadFrom(buffer)

		if e != nil {
			return
		}

		b, okay := answer(buffer[:n])

		if !okay {
			continue
		}

		if _, f := s.connection.WriteTo(b, peer); f != nil {
			return
		}
	}
}
