package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
)

func (s *Server) GetMetadata(
	x context.Context,
	r server.GetMetadataRequestObject,
) (server.GetMetadataResponseObject, error) {
	key := ""

	if r.Params.Key != nil {
		key = *r.Params.Key
	}

	if key != "" {
		facets, e := s.service.CollectionKeyFacets(x, r.Params.Collection, key)

		if e != nil {
			return server.GetMetadata500JSONResponse(*s.answer(x, e)), nil
		}

		result := make(server.GetMetadata200JSONResponse, len(facets))

		for i, f := range facets {
			result[i] = convertFacet(f)
		}

		return result, nil
	}

	facets, e := s.service.CollectionFacets(x, r.Params.Collection, nil)

	if e != nil {
		return server.GetMetadata500JSONResponse(*s.answer(x, e)), nil
	}

	result := make(server.GetMetadata200JSONResponse, len(facets))

	for i, f := range facets {
		result[i] = convertFacet(f)
	}

	return result, nil
}
