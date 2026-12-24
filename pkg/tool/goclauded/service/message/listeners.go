package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"slices"
)

func (s *Service) listeners(x context.Context, name string) ([]*session.Session, error) {
	sessions, e := s.store.ListSessions(x)

	if e != nil {
		return nil, e
	}

	var result []*session.Session

	for i := range sessions {
		v := &sessions[i]

		if v.CallsignValue() == name {
			continue
		}

		values, f := s.store.GetLabel(x, v.Identifier, constant.BroadcastLabel)

		if f != nil {
			return nil, f
		}

		if slices.Contains(values, constant.BroadcastDisabled) {
			continue
		}

		result = append(result, v)
	}

	return result, nil
}
