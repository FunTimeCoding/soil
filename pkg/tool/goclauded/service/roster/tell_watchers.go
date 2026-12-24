package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"slices"
)

func (s *Service) tellWatchers(
	x context.Context,
	sessionIdentifier string,
	body string,
	d constant.Delivery,
) error {
	sessions, e := s.store.ListSessions(x)

	if e != nil {
		return e
	}

	for i := range sessions {
		v := &sessions[i]

		if v.Identifier == sessionIdentifier {
			continue
		}

		values, f := s.store.GetLabel(
			x,
			v.Identifier,
			constant.CompactionWatchLabel,
		)

		if f != nil {
			return f
		}

		if !slices.Contains(values, constant.CompactionWatchValue) {
			continue
		}

		if _, g := s.message.SendNotification(
			x,
			v.CallsignValue(),
			constant.Compaction,
			body,
			d,
		); g != nil {
			return g
		}
	}

	return nil
}
