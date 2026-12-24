package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"net/http"
	"testing"
)

func TestShortIdentifierSurvivesDisplayPaths(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("tiny")
	assert.NoError(
		t,
		s.Store.Store.UpdateFields(
			t.Context(),
			"tiny",
			map[string]any{"turn_count": 4, "lines": 20},
		),
	)
	a := s.NewSession()
	a.Announce("short identifier")
	a.Client.MustCallTool(constant.ListSessions, map[string]any{})
	assert.Integer(
		t,
		http.StatusOK,
		s.ContextServer.Status(t, "/sessions/tiny"),
	)
	assert.Integer(
		t,
		http.StatusOK,
		s.ContextServer.Status(t, constant.SessionsPath),
	)
}
