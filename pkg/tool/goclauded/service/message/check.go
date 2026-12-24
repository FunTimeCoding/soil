package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/check_result"
)

func (s *Service) Check(x context.Context, sessionIdentifier string) (*check_result.Result, error) {
	r, e := s.store.EnsureSession(x, sessionIdentifier)

	if e != nil {
		return nil, e
	}

	if f := s.store.StampPrompt(x, sessionIdentifier, s.clock()); f != nil {
		return nil, f
	}

	result := check_result.New()
	result.Callsign = r.Callsign
	entries, e := s.store.DrainQueue(x, sessionIdentifier, r.Callsign)

	if e != nil {
		return nil, e
	}

	result.Entries = entries
	result.Changed = len(entries) > 0
	result.Context, e = s.Render(x, entries)

	if e != nil {
		return nil, e
	}

	s.watchLimit(result.Context)
	s.notify()

	return result, nil
}
