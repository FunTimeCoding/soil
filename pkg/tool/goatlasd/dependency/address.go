package dependency

func (s *Source) Address() string {
	return s.client.Address()
}
