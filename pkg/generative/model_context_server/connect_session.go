package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/header_transport"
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
		header_transport.New(
			map[string]string{webConstant.ClaudeSessionHeader: callsign},
			s.pool.Transport(),
		),
	)
}
