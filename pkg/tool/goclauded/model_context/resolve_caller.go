package model_context

import (
	"context"
	telemetryConstant "github.com/funtimecoding/soil/pkg/telemetry/constant"
	"github.com/funtimecoding/soil/pkg/telemetry/record"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/caller"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/mark3labs/mcp-go/server"
)

func (s *Server) resolveCaller(
	x context.Context,
	tool string,
) (*caller.Caller, error) {
	name, sessionIdentifier := "", ""

	if a := guard.Actor(x, ""); a.Kind == webConstant.ActorKindSession {
		found, e := s.roster.ResolveCallsign(a.Identifier)

		if e != nil {
			return nil, e
		}

		if found != "" {
			name, sessionIdentifier = a.Identifier, found
		}
	}

	if sessionIdentifier == "" {
		session := server.ClientSessionFromContext(x)

		if session == nil {
			return caller.New(), nil
		}

		bound, identifier, e := s.roster.ResolveModelContextSession(
			session.SessionID(),
		)

		if e != nil {
			return nil, e
		}

		name, sessionIdentifier = bound, identifier
	}

	s.telemetry.Record(
		record.NewDomain(
			tool,
			telemetryConstant.ModelContext,
			name,
			telemetryConstant.Success,
		),
	)
	c := caller.New()
	c.Callsign = name
	c.SessionIdentifier = sessionIdentifier

	return c, nil
}
