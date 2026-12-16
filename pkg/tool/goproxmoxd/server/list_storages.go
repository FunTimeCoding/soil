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

func (s *Server) ListStorages(
	x context.Context,
	r server.ListStoragesRequestObject,
) (server.ListStoragesResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ListStorages404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.ListStorages400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListStorages500JSONResponse(*s.answer(x, e)), nil
	}

	storages, e := s.service.ListStorages(x, instance, r.Name)

	switch {
	case validation.Is(e):
		return server.ListStorages400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.ListStorages404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.ListStorages403JSONResponse(*error_response.New(e)), nil
	case unavailable.Is(e):
		return server.ListStorages503JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.ListStorages500JSONResponse(*s.answer(x, e)), nil
	}

	var result server.ListStorages200JSONResponse

	for _, v := range storages {
		result = append(
			result,
			server.Storage{
				Name:    v.Name,
				Type:    &v.Type,
				Content: &v.Content,
				Enabled: new(v.Enabled == 1),
				Shared:  new(v.Shared == 1),
				Active:  new(v.Active == 1),
				Avail:   new(int64(v.Avail)),
				Used:    new(int64(v.Used)),
				Total:   new(int64(v.Total)),
			},
		)
	}

	return result, nil
}
