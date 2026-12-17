package service

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/keepass"
	"github.com/funtimecoding/soil/pkg/keepass/types/entry_query"
)

func (s *Service) Delete(identifier string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if e := s.writable(); e != nil {
		return e
	}

	entry, group, f := s.client.Entry(entry_query.New().Identifier(identifier))

	if f != nil {
		return f
	}

	if entry == nil {
		return not_found.New("entry", identifier)
	}

	keepass.RemoveEntry(group, identifier)

	return s.persist()
}
