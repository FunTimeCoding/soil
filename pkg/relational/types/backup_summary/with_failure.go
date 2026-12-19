package backup_summary

func (s *Summary) WithFailure(f string) *Summary {
	s.Failure = f

	return s
}
