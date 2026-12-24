package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/summary_option"
)

func (s *Server) GetSummary(
	x context.Context,
	r server.GetSummaryRequestObject,
) (server.GetSummaryResponseObject, error) {
	o := summary_option.New()

	if r.Params.Start != nil {
		o.Start = *r.Params.Start
	}

	if r.Params.End != nil {
		o.End = *r.Params.End
	}

	if r.Params.Dimension != nil {
		o.Dimension = string(*r.Params.Dimension)
	}

	rows, e := s.service.Summary(x, o)

	if e != nil {
		return server.GetSummary500JSONResponse(*s.answer(x, e)), nil
	}

	entries := make([]server.SummaryEntry, 0, len(rows))

	for _, r := range rows {
		entry := server.SummaryEntry{Tool: r.Tool, Count: int(r.Count)}

		if r.Surface != "" {
			entry.Surface = &r.Surface
		}

		if r.Kind != "" {
			entry.Kind = &r.Kind
		}

		entries = append(entries, entry)
	}

	return server.GetSummary200JSONResponse(entries), nil
}
