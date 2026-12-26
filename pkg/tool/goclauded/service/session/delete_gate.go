package session

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Service) deleteGate(
	x context.Context,
	identifier string,
	confirm string,
) (*session.Session, error) {
	r, found, e := s.store.FindSession(x, identifier)

	if e != nil {
		return nil, e
	}

	if !found {
		return nil, not_found.New(constant.SessionKind, identifier)
	}

	reason, f := s.RetentionReason(x, r)

	if f != nil {
		return nil, f
	}

	if reason == "" {
		return r, nil
	}

	if confirm == "" {
		return nil, conflict.Format("%s, confirmation required", reason)
	}

	if confirm != s.DeleteHash(x, identifier) {
		return nil, conflict.Format("confirmation does not match this session")
	}

	return r, nil
}
