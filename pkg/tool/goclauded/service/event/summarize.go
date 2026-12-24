package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) Summarize(
	x context.Context,
	sessionIdentifier string,
	name string,
	body string,
) error {
	if e := s.store.UpsertSummary(x, sessionIdentifier, name, body); e != nil {
		return e
	}

	if e := s.store.UpsertEvent(
		x,
		sessionIdentifier,
		constant.Summarize,
		name,
		map[string]string{constant.Body: body},
	); e != nil {
		return e
	}

	s.notify()
	slug, metadata, f := s.document.SessionMetadata(x, sessionIdentifier)

	if f != nil {
		return f
	}

	if slug == "" {
		return nil
	}

	s.report(
		s.document.PushSummary(context.WithoutCancel(x), slug, body, metadata),
	)

	return nil
}
