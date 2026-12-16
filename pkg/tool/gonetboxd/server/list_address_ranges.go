package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListAddressRanges(
	x context.Context,
	_ server.ListAddressRangesRequestObject,
) (server.ListAddressRangesResponseObject, error) {
	ranges, e := s.service.InternetAddressRanges(x)

	if unavailable.Is(e) {
		return server.ListAddressRanges503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListAddressRanges500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListAddressRanges200JSONResponse(
			convert.AddressRanges(ranges),
		),
		nil
}
