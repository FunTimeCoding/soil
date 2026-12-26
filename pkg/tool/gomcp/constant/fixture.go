package constant

const (
	FixtureConfiguration = `{"mcpServers": {
		"bravo": {"type": "http", "url": %[1]q, "headers": {"Authorization": "Bearer %[2]s"}},
		"lima": {"type": "http", "url": %[1]q, "headers": {"Authorization": "Bearer mike"}},
		"november": {"type": "http", "url": "http://127.0.0.1:1/mcp"},
		"oscar": {"type": "stdio", "command": "papa"}
	}}`
	FixtureServer         = "bravo"
	FixtureRejectedServer = "lima"
	FixtureClosedServer   = "november"
	FixtureAnsweringTool  = "golf"
	FixtureFailingTool    = "india"
	FixtureParameter      = "name"
	FixtureAnswer         = "hotel "
	FixtureRefusal        = "juliett refused"
	FixtureArguments      = `{"name": "kilo"}`
)
