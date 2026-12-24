package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/generative/unit/session_tester"
	"github.com/mark3labs/mcp-go/server"
	"testing"
)

func TestSelectionRemembersPerSession(t *testing.T) {
	m := server.NewMCPServer("test", "0")
	defer errors.PanicClose(m)
	one := m.WithContext(t.Context(), session_tester.New("one"))
	two := m.WithContext(t.Context(), session_tester.New("two"))
	s := selection.New()
	assert.NoError(t, s.Select(one, constant.FixtureSelectedInstance))
	assert.NoError(t, s.Select(two, constant.FixtureOtherInstance))
	active, e := s.Active(one)
	assert.NoError(t, e)
	assert.String(t, "delta", active)
	other, f := s.Active(two)
	assert.NoError(t, f)
	assert.String(t, "bravo", other)
}

func TestSelectionIsEmptyUntilChosen(t *testing.T) {
	m := server.NewMCPServer("test", "0")
	defer errors.PanicClose(m)
	x := m.WithContext(t.Context(), session_tester.New("one"))
	active, e := selection.New().Active(x)
	assert.NoError(t, e)
	assert.String(t, "", active)
}

func TestSelectionClearForgetsSession(t *testing.T) {
	m := server.NewMCPServer("test", "0")
	defer errors.PanicClose(m)
	x := m.WithContext(t.Context(), session_tester.New("one"))
	s := selection.New()
	assert.NoError(t, s.Select(x, constant.FixtureSelectedInstance))
	s.Clear("one")
	active, e := s.Active(x)
	assert.NoError(t, e)
	assert.String(t, "", active)
}

func TestSelectionRefusesContextWithoutSession(t *testing.T) {
	s := selection.New()
	assert.Error(t, s.Select(t.Context(), constant.FixtureSelectedInstance))
	_, e := s.Active(t.Context())
	assert.StringContains(t, "no model context session", e.Error())
}
