package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) GetChannel(
	x context.Context,
	r server.GetChannelRequestObject,
) (server.GetChannelResponseObject, error) {
	holder, e := s.roster.CallsignSession(x, r.Params.Callsign)

	if e != nil {
		return server.GetChannel500JSONResponse(*s.answer(x, e)), nil
	}

	if holder == nil {
		return server.GetChannel200JSONResponse(
			server.CheckResponse{Entries: []server.QueueEntry{}},
		), nil
	}

	drained, f := s.message.AwaitImmediateQueue(
		x,
		holder.Identifier,
		r.Params.Callsign,
		s.hold,
	)

	if f != nil {
		return server.GetChannel500JSONResponse(*s.answer(x, f)), nil
	}

	entries := []server.QueueEntry{}

	for _, entry := range drained {
		entries = append(
			entries,
			server.QueueEntry{
				Kind:      entry.Kind,
				Body:      entry.Body,
				Timestamp: entry.CreateTime.Format("2006-01-02T15:04:05Z"),
			},
		)
	}

	return server.GetChannel200JSONResponse(
		server.CheckResponse{
			Callsign: r.Params.Callsign,
			Changed:  len(entries) > 0,
			Entries:  entries,
		},
	), nil
}
