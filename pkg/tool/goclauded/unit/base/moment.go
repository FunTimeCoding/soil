package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Server) Moment(
	sessionIdentifier string,
	name string,
	line string,
) {
	s.t.Helper()
	assert.NoError(
		s.t,
		s.Store.Store.LogEvent(
			s.t.Context(),
			sessionIdentifier,
			constant.Moment,
			name,
			map[string]string{"line": line},
		),
	)
}
