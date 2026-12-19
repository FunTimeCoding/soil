package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/log_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
)

func (s *Server) GetLogs(
	x context.Context,
	r server.GetLogsRequestObject,
) (server.GetLogsResponseObject, error) {
	p := r.Params

	if p.Query == "" {
		return s.getLogsRefused(x, validation.New("query is required")), nil
	}

	instance, e := s.resolve(p.Instance, constant.LokiPeer, hasLoki)

	if e != nil {
		return s.getLogsRefused(x, e), nil
	}

	limit := log.Limit(number(p.Limit))
	v, e := s.log.Logs(x, instance, p.Query, text(p.Start), text(p.End), limit)

	if e != nil {
		return s.getLogsRefused(x, e), nil
	}

	return server.GetLogs200JSONResponse(*log_convert.LogResult(v, limit)), nil
}
