package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/generated/server"
)

func (s *Server) GetSnapshots(
	x context.Context,
	r server.GetSnapshotsRequestObject,
) (server.GetSnapshotsResponseObject, error) {
	snapshots, e := s.service.Snapshots(
		x,
		timeRange(r.Params.Start, r.Params.End),
		limitOr(r.Params.Limit, 1000),
	)

	if e != nil {
		return server.GetSnapshots500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetSnapshots200JSONResponse(snapshotResponses(snapshots)), nil
}
