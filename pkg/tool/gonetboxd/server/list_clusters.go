package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListClusters(
	x context.Context,
	_ server.ListClustersRequestObject,
) (server.ListClustersResponseObject, error) {
	clusters, e := s.service.Clusters(x)

	if unavailable.Is(e) {
		return server.ListClusters503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListClusters500JSONResponse(*s.answer(x, e)), nil
	}

	result := make([]*server.Cluster, 0, len(clusters))

	for _, cl := range clusters {
		entry := &server.Cluster{Identifier: cl.Identifier, Name: cl.Name}

		if cl.Raw.Type.Name != "" {
			entry.Type = &cl.Raw.Type.Name
		}

		result = append(result, entry)
	}

	return server.ListClusters200JSONResponse(result), nil
}
