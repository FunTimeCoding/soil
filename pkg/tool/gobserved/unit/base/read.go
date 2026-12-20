package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"strings"
)

func (s *Server) Read() *model_context_server.Server {
	s.t.Helper()
	result := s.Served()

	for _, w := range s.Daemon().Workers() {
		w.Start(s.t.Context())
	}

	assert.Eventually(
		s.t,
		func() bool {
			return !strings.Contains(
				result.Body(s.t, webConstant.RootPath),
				constant.FirstReadPending,
			)
		},
	)

	return result
}
