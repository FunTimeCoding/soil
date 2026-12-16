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

func (s *Server) ListStorageContent(
	x context.Context,
	r server.ListStorageContentRequestObject,
) (server.ListStorageContentResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ListStorageContent404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.ListStorageContent400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListStorageContent500JSONResponse(*s.answer(x, e)), nil
	}

	content, e := s.service.ListStorageContent(x, instance, r.Name, r.Storage)

	switch {
	case validation.Is(e):
		return server.ListStorageContent400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.ListStorageContent404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.ListStorageContent403JSONResponse(*error_response.New(e)), nil
	case unavailable.Is(e):
		return server.ListStorageContent503JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.ListStorageContent500JSONResponse(*s.answer(x, e)), nil
	}

	var result server.ListStorageContent200JSONResponse

	for _, v := range content {
		result = append(
			result,
			server.StorageContentItem{
				Volume: v.Volid,
				Format: &v.Format,
				Size:   new(int64(v.Size)),
			},
		)
	}

	return result, nil
}
