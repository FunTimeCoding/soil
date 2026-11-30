package whitelist

func (s *Service) Kept(domain string) (bool, error) {
	entries, e := s.store.Entries()

	if e != nil {
		return false, e
	}

	return keepingEntry(entries, domain) != "", nil
}
