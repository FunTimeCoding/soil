package service

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/keepass"
	"github.com/funtimecoding/soil/pkg/keepass/types/entry_query"
	"github.com/funtimecoding/soil/pkg/keepass/types/group_query"
)

func (s *Service) Move(
	identifier string,
	groupPath string,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if e := s.writable(); e != nil {
		return e
	}

	entry, source, f := s.client.Entry(entry_query.New().Identifier(identifier))

	if f != nil {
		return f
	}

	if entry == nil {
		return not_found.New("entry", identifier)
	}

	target, g := s.client.Group(group_query.New().Path(groupPath))

	if g != nil {
		return g
	}

	if target == nil {
		return not_found.New("group", groupPath)
	}

	moved := *entry
	keepass.RemoveEntry(source, identifier)
	s.touch(&moved)
	target.Entries = append(target.Entries, moved)

	return s.persist()
}
