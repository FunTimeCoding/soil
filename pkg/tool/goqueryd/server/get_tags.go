package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
)

func (s *Server) GetTags(
	x context.Context,
	_ server.GetTagsRequestObject,
) (server.GetTagsResponseObject, error) {
	tags, e := s.service.ListSourceTypes(x)

	if e != nil {
		return server.GetTags500JSONResponse(*s.answer(x, e)), nil
	}

	result := make(server.GetTags200JSONResponse, len(tags))

	for i, t := range tags {
		result[i] = &server.SourceTypeTag{
			Collection: new(t.Collection),
			PathPrefix: new(t.PathPrefix),
			SourceType: new(t.SourceType),
		}
	}

	return result, nil
}
