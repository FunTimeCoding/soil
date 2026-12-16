package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DownloadLocator(
	x context.Context,
	r server.DownloadLocatorRequestObject,
) (server.DownloadLocatorResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.DownloadLocator404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.DownloadLocator400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DownloadLocator500JSONResponse(*s.answer(x, e)), nil
	}

	e = s.service.DownloadLocator(
		x,
		instance,
		r.Name,
		r.Storage,
		r.Body.Content,
		r.Body.Filename,
		r.Body.Locator,
	)

	switch {
	case validation.Is(e):
		return server.DownloadLocator400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.DownloadLocator404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.DownloadLocator403JSONResponse(*error_response.New(e)), nil
	case unavailable.Is(e):
		return server.DownloadLocator503JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.DownloadLocator500JSONResponse(*s.answer(x, e)), nil
	}

	status := "downloaded"

	return server.DownloadLocator200JSONResponse{Status: status}, nil
}
