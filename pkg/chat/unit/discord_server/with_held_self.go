package discord_server

func WithHeldSelf(
	asked chan<- struct{},
	release <-chan struct{},
) Option {
	return func(s *Server) {
		s.asked = asked
		s.release = release
	}
}
