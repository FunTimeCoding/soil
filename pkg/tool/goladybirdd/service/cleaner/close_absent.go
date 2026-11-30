package cleaner

func (s *Service) closeAbsent() error {
	known := s.tabs.Tracked()

	if len(known) == 0 {
		return nil
	}

	tree, e := guarded(s, s.client.Tree)

	if e != nil {
		return e
	}

	s.tabs.CloseAbsent(known, tree)

	return nil
}
