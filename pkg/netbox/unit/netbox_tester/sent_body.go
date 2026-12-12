package netbox_tester

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func SentBody(
	t *testing.T,
	s *upstream_server.Server,
) map[string]any {
	t.Helper()
	var result map[string]any
	assert.FatalOnError(t, json.Unmarshal([]byte(s.LastBody()), &result))

	return result
}
