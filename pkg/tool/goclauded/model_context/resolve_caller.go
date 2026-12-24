package model_context

import (
	"context"
	telemetryConstant "github.com/funtimecoding/soil/pkg/telemetry/constant"
	"github.com/funtimecoding/soil/pkg/telemetry/record"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/caller"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (s *Server) resolveCaller(
	x context.Context,
	tool string,
) (*caller.Caller, error) {
	c := caller.New()

	if a := guard.Actor(x, ""); a.Kind == webConstant.ActorKindSession {
		found, e := s.roster.ResolveCallsign(x, a.Identifier)

		if e != nil {
			return nil, e
		}

		if found != "" {
			c.Callsign = a.Identifier
			c.SessionIdentifier = found
		}
	}

	s.telemetry.Record(
		x,
		record.NewDomain(
			tool,
			telemetryConstant.ModelContext,
			c.Callsign,
			telemetryConstant.Success,
		),
	)

	return c, nil
}
