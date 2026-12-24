package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/server"
)

func (s *Server) GetReferences(
	x context.Context,
	r server.GetReferencesRequestObject,
) (server.GetReferencesResponseObject, error) {
	references, e := s.service.PathReferences(x, r.Params.Prefix)

	if e != nil {
		return server.GetReferences500JSONResponse(*s.answer(x, e)), nil
	}

	result := make([]server.PathReference, 0, len(references))

	for _, v := range references {
		if s.skipHidden(v.Tags) {
			continue
		}

		result = append(
			result,
			server.PathReference{
				Identifier: v.Identifier,
				Name:       v.Name,
				Path:       v.Path,
			},
		)
	}

	return server.GetReferences200JSONResponse(result), nil
}
