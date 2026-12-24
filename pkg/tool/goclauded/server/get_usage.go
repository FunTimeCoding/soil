package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) GetUsage(
	x context.Context,
	_ server.GetUsageRequestObject,
) (server.GetUsageResponseObject, error) {
	result, found, e := s.usage.FindUsage(x)

	if e != nil {
		return server.GetUsage500JSONResponse(*s.answer(x, e)), nil
	}

	if !found {
		return server.GetUsage204Response{}, nil
	}

	response := server.GetUsage200JSONResponse{
		FiveHourPercent: result.FiveHourPercent,
		FiveHourReset:   result.FiveHourReset,
		SevenDayPercent: result.SevenDayPercent,
		SevenDayReset:   result.SevenDayReset,
		FablePercent:    result.FablePercent,
		FableReset:      result.FableReset,
		LastUpdated:     result.LastUpdated,
	}

	if !result.FableResetTime.IsZero() {
		response.FableResetTime = &result.FableResetTime
	}

	return response, nil
}
