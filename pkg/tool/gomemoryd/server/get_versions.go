package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/server"
)

func (s *Server) GetVersions(
	x context.Context,
	r server.GetVersionsRequestObject,
) (server.GetVersionsResponseObject, error) {
	limit := 50

	if r.Params.Limit != nil {
		limit = *r.Params.Limit
	}

	offset := 0

	if r.Params.Offset != nil {
		offset = *r.Params.Offset
	}

	versions, e := s.service.Versions(x, r.Params.Since, limit, offset)

	if e != nil {
		return server.GetVersions500JSONResponse(*s.answer(x, e)), nil
	}

	hidden, e := s.service.HiddenIdentifiers(x)

	if e != nil {
		return server.GetVersions500JSONResponse(*s.answer(x, e)), nil
	}

	entries := make([]server.VersionEntry, 0, len(versions))

	for _, v := range versions {
		if hidden[v.MemoryIdentifier] {
			continue
		}

		entries = append(
			entries,
			server.VersionEntry{
				Identifier:       int(v.Identifier),
				MemoryIdentifier: int(v.MemoryIdentifier),
				Name:             v.Name,
				Description:      v.Description,
				ChangeTime:       v.ChangeTime,
				ChangeType:       v.ChangeType,
				Source:           v.Source,
			},
		)
	}

	return server.GetVersions200JSONResponse(entries), nil
}
