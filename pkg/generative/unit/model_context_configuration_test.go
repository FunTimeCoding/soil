package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context_configuration"
	"github.com/funtimecoding/soil/pkg/generative/unit/configuration_tester"
	"testing"
)

func TestExpandFillsVariableAndDefault(t *testing.T) {
	assert.String(
		t,
		"echo/x",
		model_context_configuration.Expand(
			"${FIXTURE_SESSION}/x",
			configuration_tester.Lookup,
		),
	)
	assert.String(
		t,
		"https://charlie.example/mcp",
		model_context_configuration.Expand(
			"${FIXTURE_HOST:-https://charlie.example}/mcp",
			configuration_tester.Lookup,
		),
	)
	assert.String(
		t,
		"",
		model_context_configuration.Expand(
			"${FIXTURE_HOST}",
			configuration_tester.Lookup,
		),
	)
}

func TestFindExpandsServerHeaders(t *testing.T) {
	s, e := model_context_configuration.Find(
		configuration_tester.Configuration(t),
		constant.FixtureHeaderServer,
		configuration_tester.Lookup,
	)
	assert.NoError(t, e)
	assert.String(t, "https://bravo.example/mcp", s.Locator)
	assert.String(t, "Bearer lima", s.Headers["Authorization"])
	assert.String(t, "echo", s.Headers["X-Claude-Session"])
}

func TestFindExpandsServerLocator(t *testing.T) {
	s, e := model_context_configuration.Find(
		configuration_tester.Configuration(t),
		constant.FixtureLocatorServer,
		configuration_tester.Lookup,
	)
	assert.NoError(t, e)
	assert.String(t, "https://charlie.example/mcp", s.Locator)
}

func TestFindRefusesUnknownServerNamingKnown(t *testing.T) {
	_, e := model_context_configuration.Find(
		configuration_tester.Configuration(t),
		constant.FixtureUnknownServer,
		configuration_tester.Lookup,
	)
	assert.True(t, not_found.Is(e))
	assert.String(
		t,
		`no server "foxtrot" in .mcp.json; the servers are: bravo, charlie, delta, juliett, kilo`,
		e.Error(),
	)
}

func TestFindRefusesServerWithoutLocator(t *testing.T) {
	_, e := model_context_configuration.Find(
		configuration_tester.Configuration(t),
		constant.FixtureStdioServer,
		configuration_tester.Lookup,
	)
	assert.True(t, validation.Is(e))
	assert.String(
		t,
		`server "delta" has no url - it runs as a local command, and only an http server can be reached`,
		e.Error(),
	)
}
