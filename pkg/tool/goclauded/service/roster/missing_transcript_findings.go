package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/finding"
)

func (s *Service) missingTranscriptFindings(x context.Context) ([]*finding.Finding, error) {
	sessions, e := s.store.AllSessions(x, 0, 0)

	if e != nil {
		return nil, e
	}

	var result []*finding.Finding
	settled := s.clock().Add(-constant.CompleteTimeoutWindow)

	for _, i := range sessions {
		if _, found := s.cache.Get(i.Identifier); found {
			continue
		}

		if i.LastSeen.After(settled) {
			continue
		}

		reason, f := s.session.RetentionReason(x, &i)

		if f != nil {
			return nil, f
		}

		if reason == "" {
			result = append(
				result,
				finding.New(
					constant.MissingTranscriptEmpty,
					i.Identifier,
					"no transcript, empty, the sweep will remove it",
					1,
				),
			)

			continue
		}

		result = append(
			result,
			finding.New(
				constant.MissingTranscriptKept,
				i.Identifier,
				reason,
				1,
			),
		)
	}

	return result, nil
}
