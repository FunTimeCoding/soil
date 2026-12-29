package upstream_server

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
)

func (s *Server) BodyObject(i int) map[string]any {
	s.t.Helper()
	var result map[string]any
	assert.NoError(s.t, json.Unmarshal([]byte(s.Body(i)), &result))

	return result
}
