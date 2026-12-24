package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/enriched_session"
	"time"
)

func (s *Server) GetSessions(
	x context.Context,
	r server.GetSessionsRequestObject,
) (server.GetSessionsResponseObject, error) {
	limit := 0

	if r.Params.Limit != nil {
		limit = *r.Params.Limit
	}

	offset := 0

	if r.Params.Offset != nil {
		offset = *r.Params.Offset
	}

	peek := r.Params.Peek != nil && *r.Params.Peek
	var sessions []*enriched_session.Session
	var e error

	if r.Params.Unnamed != nil && *r.Params.Unnamed {
		sessions, e = s.roster.UnnamedSessions(x, limit, offset)
	} else {
		sessions, e = s.roster.EnrichedSessions(x, limit, offset)
	}

	if e != nil {
		return server.GetSessions500JSONResponse(*s.answer(x, e)), nil
	}

	identifiers := make([]string, 0, len(sessions))

	for _, i := range sessions {
		identifiers = append(identifiers, i.Identifier)
	}

	labels, f := s.label.SessionLabels(x, identifiers)

	if f != nil {
		return server.GetSessions500JSONResponse(*s.answer(x, f)), nil
	}

	var result []server.SessionDetail

	for _, i := range sessions {
		d := server.SessionDetail{
			Identifier: i.Identifier,
			Timestamp:  i.Timestamp,
			Lines:      i.Lines,
			TurnCount:  i.TurnCount,
		}

		if !i.LastSeen.IsZero() {
			d.LastSeen = new(i.LastSeen.UTC().Format(time.RFC3339Nano))
		}

		if i.LastPromptTime != nil {
			d.LastPromptTime = new(
				i.LastPromptTime.UTC().Format(time.RFC3339Nano),
			)
		}

		if i.LastTurnEndTime != nil {
			d.LastTurnEndTime = new(
				i.LastTurnEndTime.UTC().Format(time.RFC3339Nano),
			)
		}

		if i.CloseTime != nil {
			d.CloseTime = new(i.CloseTime.UTC().Format(time.RFC3339Nano))
		}

		if i.Name != "" {
			d.Name = &i.Name
		}

		if i.Slug != "" {
			d.Slug = &i.Slug
		}

		if i.WorkDirectory != "" {
			d.WorkDirectory = &i.WorkDirectory
		}

		if i.Branch != "" {
			d.Branch = &i.Branch
		}

		if i.Alias != "" {
			d.Alias = &i.Alias
		}

		if i.Description != "" {
			d.Description = &i.Description
		}

		if entries := labels[i.Identifier]; len(entries) > 0 {
			carried := make([]server.LabelEntry, 0, len(entries))

			for _, entry := range entries {
				carried = append(
					carried,
					server.LabelEntry{Key: entry.Key, Value: entry.Value},
				)
			}

			d.Labels = &carried
		}

		if peek {
			preview := s.transcript.FirstUserMessage(i.Identifier)

			if len(preview) > 60 {
				preview = preview[:60]
			}

			if preview != "" {
				d.Preview = &preview
			}
		}

		result = append(result, d)
	}

	return server.GetSessions200JSONResponse{Sessions: result}, nil
}
