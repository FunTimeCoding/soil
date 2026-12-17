package service

import "github.com/funtimecoding/soil/pkg/keepass/types/entry_query"

func (s *Service) Reveal(identifier string) (string, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.refresh()
	entry, _, e := s.client.Entry(entry_query.New().Identifier(identifier))

	if e != nil || entry == nil {
		return "", false
	}

	return entry.GetPassword(), true
}
