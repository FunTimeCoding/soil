package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_client"
	"github.com/funtimecoding/soil/pkg/generative/model_context_client/session_header"
	"testing"
)

func (s *Server) ConnectSession(
	t *testing.T,
	callsign string,
) *model_context_client.Client {
	t.Helper()

	return model_context_client.New(
		t,
		s.Port,
		session_header.Transport{Base: s.pool.Transport(), Callsign: callsign},
	)
}
