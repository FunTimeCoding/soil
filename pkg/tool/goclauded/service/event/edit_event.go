package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
)

func (s *Service) EditEvent(
	x context.Context,
	identifier uint,
	message string,
) (*event.Event, error) {
	edited, e := s.store.EditEvent(x, identifier, message)

	if e != nil {
		return nil, e
	}

	switch edited.Kind {
	case constant.Summarize:
		if f := s.store.UpdateSummaryBody(x, edited.SessionIdentifier, message); f != nil {
			return edited, f
		}

		slug, metadata, f := s.document.SessionMetadata(
			x,
			edited.SessionIdentifier,
		)

		if f != nil {
			return edited, f
		}

		if slug != "" {
			s.report(
				s.document.PushSummary(
					context.WithoutCancel(x),
					slug,
					message,
					metadata,
				),
			)
		}
	case constant.Complete:
		topic := edited.Metadata[constant.Topic]

		if f := s.store.UpdateCompletionSummary(
			x,
			edited.SessionIdentifier,
			topic,
			message,
		); f != nil {
			return edited, f
		}

		slug, metadata, f := s.document.SessionMetadata(
			x,
			edited.SessionIdentifier,
		)

		if f != nil {
			return edited, f
		}

		if slug != "" {
			c, f := s.store.TopicCompletion(x, edited.SessionIdentifier, topic)

			if f == nil && c != nil {
				s.report(
					s.document.PushCompletion(
						context.WithoutCancel(x),
						slug,
						c,
						message,
						metadata,
					),
				)
			}
		}
	}

	s.notify()

	return edited, nil
}
