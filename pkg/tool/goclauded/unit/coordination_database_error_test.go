package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestResolveCallerDatabaseError(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce(a.Name(), "working")
	s.CloseDaemon()
	result := a.MustCallToolError(constant.SessionStatus, nil)
	assert.StringContains(t, "sql: database is closed", result)
	assert.StringContains(t, `"event_identifier"`, result)
}
