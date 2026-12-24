package session

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/session_view"
)

func (s *Service) SessionView(
	x context.Context,
	query string,
) (*session_view.View, error) {
	d, e := s.SessionDetail(x, query)

	if e != nil {
		return nil, e
	}

	result := session_view.New(d)

	if result.Labels, e = s.label.Labels(x, d.Identifier); e != nil {
		return nil, e
	}

	loads, f := s.transcript.SessionContextLoads(x, d.Identifier)

	if unavailable.Is(f) {
		result.LoadsHidden = f.Error()
	} else if f != nil {
		return nil, f
	}

	result.Loads = loads

	if result.Pulses, e = s.message.SessionPulses(x, d.Identifier); e != nil {
		return nil, e
	}

	if result.Cruise, e = s.cruise.Setting(x, d.Identifier); e != nil {
		return nil, e
	}

	result.CruiseGrace = s.cruise.Grace(result.Cruise)
	result.DeleteHash = s.DeleteHash(x, d.Identifier)

	return result, nil
}
