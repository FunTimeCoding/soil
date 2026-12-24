package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetSessionWindow(
	x context.Context,
	r server.GetSessionWindowRequestObject,
) (server.GetSessionWindowResponseObject, error) {
	count := 0

	if r.Params.Count != nil {
		count = *r.Params.Count
	}

	blocks, e := s.search.ReadConversation(
		x,
		r.Identifier,
		r.Params.Around,
		count,
	)

	if e != nil {
		return server.GetSessionWindow500JSONResponse(*s.answer(x, e)), nil
	}

	if len(blocks) == 0 {
		return server.GetSessionWindow404JSONResponse(
			*error_response.New(
				not_found.Format(
					"no block %s in conversation %s",
					r.Params.Around,
					r.Identifier,
				),
			),
		), nil
	}

	result := []server.WindowBlock{}

	for _, b := range blocks {
		result = append(
			result,
			server.WindowBlock{
				Identifier: b.Identifier,
				Role:       b.Role,
				Kind:       b.Kind,
				At:         b.TurnTime,
				Text:       b.Text,
			},
		)
	}

	return server.GetSessionWindow200JSONResponse{Blocks: result}, nil
}
