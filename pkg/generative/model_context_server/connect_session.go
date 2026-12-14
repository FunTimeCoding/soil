package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_client"
	"github.com/funtimecoding/soil/pkg/generative/model_context_client/session_header"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"testing"
)

func (s *Server) ConnectSession(
	t *testing.T,
	callsign string,
) *model_context_client.Client {
	t.Helper()

	return model_context_client.New(
		t,
		s.Address(webConstant.ModelContextPath),
		session_header.Transport{Base: s.pool.Transport(), Callsign: callsign},
	)
}
