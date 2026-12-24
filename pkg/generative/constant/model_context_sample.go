package constant

const (
	FixtureModelContextConfiguration = `{"mcpServers": {
  "kilo": {"type": "http", "url": "https://kilo.example/mcp"},
  "delta": {"type": "stdio", "command": "delta"},
  "bravo": {"type": "http", "url": "https://bravo.example/mcp", "headers": {"Authorization": "Bearer lima", "X-Claude-Session": "${FIXTURE_SESSION:-}"}},
  "juliett": {"type": "http", "url": "https://juliett.example/mcp"},
  "charlie": {"type": "http", "url": "${FIXTURE_HOST:-https://charlie.example}/mcp", "headers": {}}
}}`
	FixtureExpansionName  = "FIXTURE_SESSION"
	FixtureExpansionValue = "echo"
	FixtureUnknownServer  = "foxtrot"
	FixtureHeaderServer   = "bravo"
	FixtureLocatorServer  = "charlie"
	FixtureStdioServer    = "delta"

	FixtureUnknownEmbedScheme = "bravo"
	FixtureToolEvent          = "echo"
	FixtureResourceEvent      = "foxtrot"
	FixtureSelectedInstance   = "delta"
	FixtureOtherInstance      = "bravo"
	FixtureVerifierAudience   = "delta"
	FixtureToolPanic          = "bravo"
	FixturePanickingResource  = "charlie"
	FixtureResourcePanic      = "delta"
)
