package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetDocument(
	x context.Context,
	r server.GetDocumentRequestObject,
) (server.GetDocumentResponseObject, error) {
	document, _, e := s.service.GetDocument(x, r.Params.Path)

	if validation.Is(e) {
		return server.GetDocument400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetDocument404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetDocument500JSONResponse(*s.answer(x, e)), nil
	}

	result := server.GetDocument200JSONResponse{
		Collection:  document.Collection,
		FilePath:    document.FilePath,
		Hash:        document.Hash,
		Path:        document.Path,
		Title:       document.Title,
		VirtualPath: document.VirtualPath,
	}

	if document.Body != "" {
		result.Body = new(document.Body)
	}

	if document.Context != "" {
		result.Context = new(document.Context)
	}

	return result, nil
}
