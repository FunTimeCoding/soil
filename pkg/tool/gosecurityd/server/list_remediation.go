package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListRemediation(
	x context.Context,
	r server.ListRemediationRequestObject,
) (server.ListRemediationResponseObject, error) {
	p := r.Params
	selected, e := convert.Selection(
		p.Show,
		p.Label,
		p.Search,
		p.Score,
		constant.CriticalScore,
	)

	if e != nil {
		return server.ListRemediation400JSONResponse(*error_response.New(e)), nil
	}

	result, f := s.remediation.List(x, selected)

	if validation.Is(f) {
		return server.ListRemediation400JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.ListRemediation500JSONResponse(*s.answer(x, f)), nil
	}

	return server.ListRemediation200JSONResponse(
		*convert.RemediationList(result),
	), nil
}
