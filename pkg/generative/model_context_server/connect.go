package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"testing"
)

func (s *Server) Connect(t *testing.T) *model_context_client.Client {
	t.Helper()

	return model_context_client.New(
		t,
		s.Address(webConstant.ModelContextPath),
		s.pool.Transport(),
	)
}
