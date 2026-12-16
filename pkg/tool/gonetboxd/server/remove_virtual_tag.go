package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) RemoveVirtualTag(
	x context.Context,
	r server.RemoveVirtualTagRequestObject,
) (server.RemoveVirtualTagResponseObject, error) {
	vm, e := s.service.RemoveVirtualTag(x, r.Name, r.Tag)

	if not_found.Is(e) {
		return server.RemoveVirtualTag404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.RemoveVirtualTag400JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.RemoveVirtualTag409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.RemoveVirtualTag503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.RemoveVirtualTag500JSONResponse(*s.answer(x, e)), nil
	}

	entry := server.VirtualMachine{Identifier: vm.Identifier, Name: vm.Name}

	if len(vm.Tags) > 0 {
		entry.Tags = &vm.Tags
	}

	return server.RemoveVirtualTag200JSONResponse(entry), nil
}
