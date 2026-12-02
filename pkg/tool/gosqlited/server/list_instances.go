package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/server"
)

func (s *Server) ListInstances(
	_ context.Context,
	_ server.ListInstancesRequestObject,
) (server.ListInstancesResponseObject, error) {
	result := []server.Instance{}

	for _, i := range s.inventory.Instances {
		result = append(result, server.Instance{Name: i.Name, Path: i.Path})
	}

	return server.ListInstances200JSONResponse(result), nil
}
