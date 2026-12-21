package socket

func (s *Socket) Address() string {
	return s.client.Host()
}
