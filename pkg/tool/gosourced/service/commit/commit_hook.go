package commit

func (s *Service) CommitHook(f func()) {
	s.commitHook = f
}
