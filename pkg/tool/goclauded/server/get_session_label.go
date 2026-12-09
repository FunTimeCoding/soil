package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) GetSessionLabel(
	x context.Context,
	r server.GetSessionLabelRequestObject,
) (server.GetSessionLabelResponseObject, error) {
	labels, e := s.label.LabelsBySession(r.Identifier)

	if e != nil {
		return server.GetSessionLabel500JSONResponse(*s.answer(x, e)), nil
	}

	entries := make([]server.LabelEntry, 0, len(labels))

	for _, l := range labels {
		entries = append(entries, server.LabelEntry{Key: l.Key, Value: l.Value})
	}

	return server.GetSessionLabel200JSONResponse(
		server.SessionLabelResponse{Labels: entries},
	), nil
}
