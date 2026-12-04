package shell

func (s *Shell) Send(b []byte) error {
	_, e := s.input.Write(b)

	return e
}
