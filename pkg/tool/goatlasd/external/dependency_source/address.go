package dependency_source

func (s *Source) Address() string {
	return s.client.Address()
}
