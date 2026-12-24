package whitelist

import "context"

func (s *Service) Kept(x context.Context, domain string) (bool, error) {
	entries, e := s.store.Entries(x)

	if e != nil {
		return false, e
	}

	return keepingEntry(entries, domain) != "", nil
}
