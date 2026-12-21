package login

func (s *Client) Close() {
	s.pool.Close()
}
