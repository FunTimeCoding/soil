package session

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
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
		return nil, refusal.New(
			fmt.Sprintf("session not found: %s", identifier),
		)
	}

	empty, f := s.EmptyRefusal(x, r)

	if f != nil {
		return nil, f
	}

	if empty == nil {
		return r, nil
	}

	if confirm == "" {
		return nil, refusal.New(
			fmt.Sprintf("%s, confirmation required", empty.Error()),
		)
	}

	if confirm != s.DeleteHash(x, identifier) {
		return nil, refusal.New("confirmation does not match this session")
	}

	return r, nil
}
