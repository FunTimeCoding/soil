package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
	"github.com/prometheus/common/model"
	"time"
)

func (s *Server) GetRoster(
	x context.Context,
	r server.GetRosterRequestObject,
) (server.GetRosterResponseObject, error) {
	var window time.Duration

	if r.Params.SeenWithin != nil {
		d, e := model.ParseDuration(*r.Params.SeenWithin)

		if e != nil {
			return server.GetRoster400JSONResponse(
				*error_response.New(
					validation.New(
						"seen_within is not a duration (24h, 7d): %s",
						*r.Params.SeenWithin,
					),
				),
			), nil
		}

		window = time.Duration(d)
	}

	entries, e := s.roster.Roster(x, window)

	if e != nil {
		if validation.Is(e) {
			return server.GetRoster400JSONResponse(*error_response.New(e)), nil
		}

		return server.GetRoster500JSONResponse(*s.answer(x, e)), nil
	}

	result := server.GetRoster200JSONResponse{
		Entries: make([]server.RosterEntry, 0, len(entries)),
	}

	for _, v := range entries {
		result.Entries = append(
			result.Entries,
			server.RosterEntry{
				Callsign:   v.Callsign,
				Identifier: v.Identifier,
				LastSeen:   v.LastSeen,
				Listed:     v.Listed,
			},
		)
	}

	return result, nil
}
