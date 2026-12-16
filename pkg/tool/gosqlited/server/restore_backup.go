package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) RestoreBackup(
	x context.Context,
	r server.RestoreBackupRequestObject,
) (server.RestoreBackupResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Body.Instance)

	if not_selected.Is(e) {
		return server.RestoreBackup400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.RestoreBackup404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.RestoreBackup500JSONResponse(*s.answer(x, e)), nil
	}

	path, e := s.backup.Restore(x, instance, r.Name)

	if validation.Is(e) {
		return server.RestoreBackup400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.RestoreBackup404JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.RestoreBackup409JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.RestoreBackup500JSONResponse(*s.answer(x, e)), nil
	}

	return server.RestoreBackup200JSONResponse{
		Instance: instance,
		Backup:   r.Name,
		Path:     path,
	}, nil
}
