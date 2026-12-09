package sign_in

func (s *SignIn) Close() {
	s.pool.Close()
}
