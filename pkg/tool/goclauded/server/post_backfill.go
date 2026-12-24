package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/backfill_result"
)

func (s *Server) PostBackfill(
	x context.Context,
	r server.PostBackfillRequestObject,
) (server.PostBackfillResponseObject, error) {
	var result *backfill_result.Result
	var e error

	if r.Params.Cold != nil && *r.Params.Cold {
		result, e = s.transcript.ColdBackfillAllSessions(x)
	} else {
		result, e = s.transcript.BackfillAllSessions(x)
	}

	if e != nil {
		return server.PostBackfill500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostBackfill200JSONResponse{
		Enriched: result.Enriched,
		Skipped:  result.Skipped,
	}, nil
}
