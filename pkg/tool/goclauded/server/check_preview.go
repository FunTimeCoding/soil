package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) checkPreview(
	x context.Context,
	sessionIdentifier string,
) (server.GetCheckResponseObject, error) {
	callsign, e := s.roster.SessionCallsign(x, sessionIdentifier)

	if e != nil {
		return server.GetCheck500JSONResponse(*s.answer(x, e)), nil
	}

	if callsign == "" {
		return server.GetCheck200JSONResponse{
			Changed: false,
			Entries: []server.QueueEntry{},
		}, nil
	}

	entries, e := s.message.PeekQueue(x, sessionIdentifier, callsign)

	if e != nil {
		return server.GetCheck500JSONResponse(*s.answer(x, e)), nil
	}

	text, e := s.message.Render(x, entries)

	if e != nil {
		return server.GetCheck500JSONResponse(*s.answer(x, e)), nil
	}

	var result []server.QueueEntry

	for _, entry := range entries {
		result = append(
			result,
			server.QueueEntry{
				Kind:      entry.Kind,
				Body:      entry.Body,
				Timestamp: entry.CreateTime.Format("2006-01-02T15:04:05Z"),
			},
		)
	}

	if result == nil {
		result = []server.QueueEntry{}
	}

	return server.GetCheck200JSONResponse{
		Callsign: callsign,
		Changed:  len(result) > 0,
		Context:  text,
		Entries:  result,
	}, nil
}
