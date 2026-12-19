package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostPackage(
	x context.Context,
	r server.PostPackageRequestObject,
) (server.PostPackageResponseObject, error) {
	e := s.service.Upload(
		x,
		r.Version,
		r.Repository,
		r.Architecture,
		r.File,
		r.Body,
	)

	if validation.Is(e) {
		return server.PostPackage400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PostPackage500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostPackage201Response{}, nil
}
