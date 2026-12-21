package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/base"
	"testing"
)

func TestOpenAddAsksForActor(t *testing.T) {
	assert.True(t, base.New(t).AddOffersActor())
}

func TestSignedOnAddTakesSessionFromHeader(t *testing.T) {
	s := base.New(t, model_context_server.WithAuthentication())
	assert.False(t, s.AddOffersActor())
	s.ContextServer.ConnectSession(t, "Kilo").MustCallTool(
		constant.AddEntry,
		map[string]any{constant.Action: "restarted web server"},
	)
	listed, e := s.MaintenanceClient().GetEntries(
		t.Context(),
		entry_filter.New(),
	)
	assert.NoError(t, e)
	assert.String(t, "session", listed[0].ActorKind)
	assert.String(t, "Kilo", listed[0].ActorName)
}

func TestSignedOnAddWithoutHeaderRefused(t *testing.T) {
	s := base.New(t, model_context_server.WithAuthentication())
	assert.StringContains(
		t,
		"sent no X-Claude-Session",
		s.Tools().MustCallToolError(
			constant.AddEntry,
			map[string]any{constant.Action: "restarted web server"},
		),
	)
	listed, e := s.MaintenanceClient().GetEntries(
		t.Context(),
		entry_filter.New(),
	)
	assert.NoError(t, e)
	assert.Count(t, 0, listed)
}
