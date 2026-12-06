package service

import "github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"

func (s *Service) Entry(identifier uint) (*entry.Entry, error) {
	result, e := s.store.Get(identifier)

	if e != nil {
		return nil, e
	}

	if f := s.name(result); f != nil {
		return nil, f
	}

	return result, nil
}
