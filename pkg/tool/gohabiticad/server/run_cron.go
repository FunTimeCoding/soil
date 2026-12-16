package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) RunCron(
	x context.Context,
	_ server.RunCronRequestObject,
) (server.RunCronResponseObject, error) {
	result, e := s.service.Cron(x)

	if forbidden.Is(e) {
		return server.RunCron403JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.RunCron409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.RunCron503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.RunCron500JSONResponse(*s.answer(x, e)), nil
	}

	return server.RunCron200JSONResponse(*convert.CronResult(result)), nil
}
