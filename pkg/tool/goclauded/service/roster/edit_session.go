package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/argument/edit_session"
)

func (s *Service) EditSession(
	x context.Context,
	identifier string,
	a *edit_session.Session,
) error {
	if a.Alias != nil && *a.Alias != "" {
		owner, e := s.store.AliasOwner(x, *a.Alias)

		if e != nil {
			return e
		}

		if owner != "" && owner != identifier {
			return conflict.Format(
				"alias already in use: %q is used by session %s",
				*a.Alias,
				owner,
			)
		}
	}

	if e := s.store.EditSession(x, identifier, a); e != nil {
		return e
	}

	s.notify()

	return nil
}
