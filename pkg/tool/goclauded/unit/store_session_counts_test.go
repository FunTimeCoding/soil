package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestCountSessionEvents(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EnsureSession("session-2")
	assert.NoError(
		t,
		s.Store.LogEvent(
			t.Context(),
			"session-1",
			constant.Announce,
			"Ash",
			map[string]string{constant.Topic: "first"},
		),
	)
	assert.NoError(
		t,
		s.Store.LogEvent(
			t.Context(),
			"session-1",
			constant.Complete,
			"Ash",
			map[string]string{},
		),
	)
	assert.NoError(
		t,
		s.Store.LogEvent(
			t.Context(),
			"session-2",
			constant.Announce,
			"Blair",
			map[string]string{constant.Topic: "other"},
		),
	)
	count, e := s.Store.CountSessionEvents(t.Context(), "session-1")
	assert.NoError(t, e)
	assert.Integer(t, 2, count)
	metadata, f := s.Store.CountSessionEventMetadata(t.Context(), "session-1")
	assert.NoError(t, f)
	assert.Integer(t, 1, metadata)
	other, g := s.Store.CountSessionEvents(t.Context(), "session-2")
	assert.NoError(t, g)
	assert.Integer(t, 1, other)
	absent, h := s.Store.CountSessionEvents(t.Context(), "session-3")
	assert.NoError(t, h)
	assert.Integer(t, 0, absent)
}
