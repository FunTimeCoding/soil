package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestAllowSetForbidden(t *testing.T) {
	s := service_tester.New(t)
	s.Check("session-1")
	_, e := s.Label.SetLabel(
		t.Context(),
		"session-1",
		"",
		"",
		constant.AllowLabel,
		"curl",
	)
	assert.True(t, forbidden.Is(e))
	assert.String(t, "", s.Labelled(constant.AllowLabel))
}

func TestAllowAddForbidden(t *testing.T) {
	s := service_tester.New(t)
	s.Check("session-1")
	_, e := s.Label.AddLabel(
		t.Context(),
		"session-1",
		"",
		"",
		constant.AllowLabel,
		"ssh",
	)
	assert.True(t, forbidden.Is(e))
	assert.String(t, "", s.Labelled(constant.AllowLabel))
}

func TestAllowSwapForbidden(t *testing.T) {
	s := service_tester.New(t)
	s.Check("session-1")
	_, e := s.Label.SwapLabel(
		t.Context(),
		"session-1",
		"",
		constant.AllowLabel,
		"",
		"rm",
	)
	assert.True(t, forbidden.Is(e))
	assert.String(t, "", s.Labelled(constant.AllowLabel))
}

func TestAllowClearAllowed(t *testing.T) {
	s := service_tester.New(t)
	s.Check("session-1")
	assert.String(
		t,
		"allow (not set)",
		s.SetLabel("session-1", constant.AllowLabel, ""),
	)
	assert.String(
		t,
		"allow (not set)",
		s.RemoveLabel("session-1", constant.AllowLabel, "curl"),
	)
}

func TestLightAddsAndClearsToggle(t *testing.T) {
	s := service_tester.New(t)
	s.Check("session-1")
	_, e := s.Label.Light(t.Context(), "session-1", "curl", true)
	assert.NoError(t, e)
	_, f := s.Label.Light(
		t.Context(),
		"session-1",
		constant.GitWriteToggle,
		true,
	)
	assert.NoError(t, f)
	assert.String(t, "curl,git-write", s.Labelled(constant.AllowLabel))
	_, g := s.Label.Light(t.Context(), "session-1", "curl", false)
	assert.NoError(t, g)
	assert.String(t, "git-write", s.Labelled(constant.AllowLabel))
}

func TestLightRefusesUnknownToggle(t *testing.T) {
	s := service_tester.New(t)
	s.Check("session-1")
	_, e := s.Label.Light(t.Context(), "session-1", "python3", true)
	assert.True(t, refusal.Is(e))
	assert.String(t, "", s.Labelled(constant.AllowLabel))
}

func TestOtherKeySetAllowed(t *testing.T) {
	s := service_tester.New(t)
	s.Check("session-1")
	s.SetLabel("session-1", constant.FixtureLabelKey, "curl")
	assert.String(t, "curl", s.Labelled(constant.FixtureLabelKey))
}
