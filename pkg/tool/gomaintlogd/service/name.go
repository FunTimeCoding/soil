package service

import "github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"

func (s *Service) name(entries ...*entry.Entry) error {
	names, e := s.store.KnownNames(entries...)

	if e != nil {
		return e
	}

	for _, n := range entries {
		n.ActorName = n.Actor.Shown(names)
	}

	return nil
}
