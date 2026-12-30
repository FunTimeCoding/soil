package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateAuthorityKey(
	x context.Context,
	r server.CreateAuthorityKeyRequestObject,
) (server.CreateAuthorityKeyResponseObject, error) {
	result, e := s.service.CreateAuthorityKey(x, r.Body.CommonName)

	if validation.Is(e) {
		return server.CreateAuthorityKey400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateAuthorityKey503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateAuthorityKey500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateAuthorityKey200JSONResponse{
		Key:     result.Key,
		Request: result.Text,
	}, nil
}
