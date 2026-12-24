package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
)

func (s *Service) name(x context.Context, entries ...*entry.Entry) error {
	names, e := s.store.KnownNames(x, entries...)

	if e != nil {
		return e
	}

	for _, n := range entries {
		n.ActorName = n.Actor.Shown(names)
	}

	return nil
}
